#!/usr/bin/env python3
"""Build the Android package of the modpack.

The steps mirror `pack/build.py` — reset the disposable source tree, copy the mods in,
apply their native mixins — and then build the game for `aarch64-linux-android` through
`crates/sunrise-android`, the NativeActivity `cdylib` that `pack/android/android.patch` adds
and `pack/android/crate/` carries. The prepared game files the PC prepares are not shipped
beside the game on a phone: they go into the APK's assets, and `sunrise-android` unpacks
them into the app's private folder on the first start.

No Gradle and no Java: `android.app.NativeActivity` is the activity, so the package is
`aapt2 link` + the `.so` and the assets + `zipalign` + `apksigner`.
"""

from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
import os
import shutil
import subprocess
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PACK = ROOT / "pack"
ANDROID = PACK / "android"
PROFILE = PACK / "profile.toml"

# The target is the phone's own, with one change: Rust's built-in Android targets turn
# `thread_local!` into one `pthread_key_create` slot each, and bionic allows 128 of them, so a
# game of this size aborts with "out of TLS keys" as soon as the server side starts using its
# own. `pack/android/<TARGET>.json` is the built-in spec with native TLS enabled instead, which
# costs a `-Z build-std` and the emutls runtime the NDK ships. It keeps the built-in target's
# name so that crates with `[target.aarch64-linux-android.dependencies]` still resolve.
TARGET = "aarch64-linux-android"
TARGET_SPEC = ANDROID / f"{TARGET}.json"
API = 26
PACKAGE = "io.github.sunrise.minerust"
LIB_NAME = "libsunrise_android.so"
ASSETS = "assets/"
RESOURCES_LIST = "resources.list"
MODS_LIST = "native-mods.list"
NEWLINE = chr(10)

# Beside the game on a PC; below `.local/` of the game folder here (launch_options.rs).
GAME_FILES = "sunrise-client"


def sdk_root() -> Path:
    for name in ("ANDROID_HOME", "ANDROID_SDK_ROOT"):
        value = os.environ.get(name)
        if value:
            return Path(value)
    return Path("C:/Android/android-sdk")


def ndk_root() -> Path:
    value = os.environ.get("ANDROID_NDK_HOME")
    if value:
        return Path(value)
    found = sorted((sdk_root() / "ndk").glob("*"), key=lambda p: p.name)
    if not found:
        raise SystemExit(f"no NDK under {sdk_root() / 'ndk'}")
    return found[-1]


def build_tools() -> Path:
    found = sorted((sdk_root() / "build-tools").glob("*"), key=lambda p: p.name)
    if not found:
        raise SystemExit(f"no build-tools under {sdk_root() / 'build-tools'}")
    return found[-1]


def platform_jar() -> Path:
    found = sorted((sdk_root() / "platforms").glob("android-*"), key=lambda p: p.name)
    if not found:
        raise SystemExit(f"no platforms under {sdk_root() / 'platforms'}")
    return found[-1] / "android.jar"


def run(cmd: list, cwd: Path | None = None, env: dict | None = None, check: bool = True):
    print("$", " ".join(str(c) for c in cmd), flush=True)
    proc = subprocess.run(cmd, cwd=cwd, env=env, text=True)
    if check and proc.returncode != 0:
        raise SystemExit(f"command failed with {proc.returncode}: {cmd}")
    return proc


def builtins_archive() -> Path:
    """The NDK's compiler-rt, which carries the emutls runtime `#[thread_local]` lowers to."""
    root = ndk_root() / "toolchains/llvm/prebuilt/windows-x86_64/lib/clang"
    found = sorted(root.glob("*/lib/linux/libclang_rt.builtins-aarch64-android.a"))
    if not found:
        raise SystemExit(f"no compiler-rt for arm64 in {root}")
    return found[-1]


def toolchain_env() -> dict:
    """The NDK's clang for `aarch64-linux-android`, as cargo and `cc` look for it."""
    bin = ndk_root() / "toolchains/llvm/prebuilt/windows-x86_64/bin"
    if not bin.is_dir():
        raise SystemExit(f"no NDK toolchain at {bin}")
    env = dict(os.environ)
    suffix = TARGET.replace("-", "_")
    env[f"CC_{suffix}"] = str(bin / f"aarch64-linux-android{API}-clang.cmd")
    env[f"CXX_{suffix}"] = str(bin / f"aarch64-linux-android{API}-clang++.cmd")
    env[f"AR_{suffix}"] = str(bin / "llvm-ar.exe")
    env[f"RANLIB_{suffix}"] = str(bin / "llvm-ranlib.exe")
    env[f"CARGO_TARGET_{TARGET.upper().replace('-', '_')}_LINKER"] = str(
        bin / f"aarch64-linux-android{API}-clang.cmd"
    )
    env["RUSTC_BOOTSTRAP"] = "1"
    env[f"CARGO_TARGET_{TARGET.upper().replace('-', '_')}_RUSTFLAGS"] = (
        f"-C link-arg={builtins_archive()}"
    )
    return env


def pack_script():
    """`pack/build.py`, whose modpack steps this script reuses."""
    spec = importlib.util.spec_from_file_location("packbuild", PACK / "build.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def source_files(resources: Path) -> list[tuple[str, Path]]:
    """The prepared game files, by their name below the resources folder."""
    skipped = {"sunrise-data.bin"}
    files: list[tuple[str, Path]] = []
    for path in sorted(resources.rglob("*")):
        if not path.is_file():
            continue
        name = path.relative_to(resources).as_posix()
        if name in skipped or name.endswith(".log"):
            continue
        files.append((name, path))
    return files


def resources_version(files: list[tuple[str, Path]]) -> str:
    digest = hashlib.sha256()
    for name, path in files:
        digest.update(name.encode())
        digest.update(str(path.stat().st_size).encode())
    return digest.hexdigest()[:16]


def prepare(pack, reset: bool) -> None:
    profile = pack.tomllib.loads(PROFILE.read_text(encoding="utf-8"))
    src = (ROOT / profile["game"]["source"]).resolve()
    base = pack.source_revision(src)
    if reset:
        print(f"resetting {src} to {base}")
        pack.run(["git", "reset", "--hard", base], cwd=src)
        pack.run(["git", "clean", "-fd"], cwd=src)

    crates = []
    native_mods = []
    for mod_id, crate, mod_src, source_data in pack.discover_mods(include_package_only=True):
        print(f"adding {mod_id} from {mod_src}")
        mod_dir = src / "extras/mods" / mod_id
        pack.copy_mod(mod_src, mod_dir)
        pack.write_builtin_manifest(mod_src, mod_dir)
        pack.write_builtin_cargo(crate, mod_src, mod_dir)
        pack.append_builtin_entry(mod_dir / "src/lib.rs")
        crates.append((crate, mod_id))
        if source_data.get("native", {}).get("mixin"):
            native_mods.append((source_data, mod_src))

    pack.patch_official_cargo(src, crates)
    pack.patch_client_gameplay_cargo(src, crates)
    pack.patch_builtin_package_files(src)
    pack.apply_mixins(src, native_mods, profile, base)

    print("applying pack/android/android.patch")
    run(["git", "apply", "--verbose", str(ANDROID / "android.patch")], cwd=src)

    crate = src / "crates/sunrise-android"
    if crate.exists():
        shutil.rmtree(crate)
    shutil.copytree(ANDROID / "crate", crate)


def stage_builtins(src: Path, target: Path, env: dict) -> None:
    """The built-in mods' packages, which the game reads beside itself (`sunrise-native-mods`)."""
    if target.exists():
        shutil.rmtree(target)
    target.mkdir(parents=True)
    run(
        ["cargo", "run", "-q", "-p", "xtask", "--", "stage-builtins", "client", str(target)],
        cwd=src,
        env=env,
    )


def build_so(src: Path, release: bool, resources: str, env: dict) -> Path:
    env = dict(env)
    env["SUNRISE_ANDROID_RESOURCES"] = resources
    cargo = [
        "cargo", "build",
        "--target", str(TARGET_SPEC),
        "-Z", "json-target-spec",
        "-Z", "build-std=std",
        "-p", "sunrise-android",
    ]
    if release:
        cargo.append("--release")
    run(cargo, cwd=src, env=env)
    profile = "release" if release else "debug"
    so = src / "target" / TARGET / profile / LIB_NAME
    strip(so)
    return so


def strip(so: Path) -> None:
    """The library links with its symbols; the package needs none of them."""
    strip_tool = ndk_root() / "toolchains/llvm/prebuilt/windows-x86_64/bin/llvm-strip.exe"
    if strip_tool.is_file():
        run([str(strip_tool), "--strip-unneeded", str(so)])


def apk_path(out: Path, release: bool) -> Path:
    return out / ("minerust-android-release.apk" if release else "minerust-android-debug.apk")


def assemble(
    out: Path,
    so: Path,
    resources: Path,
    files: list[tuple[str, Path]],
    builtins: Path,
    release: bool,
) -> Path:
    work = out / "apk"
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    tools = build_tools()
    base = work / "base.apk"
    run(
        [
            str(tools / "aapt2.exe"),
            "link",
            "-o", str(base),
            "--manifest", str(ANDROID / "AndroidManifest.xml"),
            "-I", str(platform_jar()),
            "--min-sdk-version", str(API),
            "--target-sdk-version", "35",
        ]
    )
    unsigned = work / "unsigned.apk"
    shutil.copy2(base, unsigned)
    packages = sorted(p for p in builtins.rglob("*") if p.is_file())
    print(
        f"packing {len(files)} game files and {len(packages)} built-in mod files "
        f"into {unsigned.name}"
    )
    with zipfile.ZipFile(unsigned, "a", zipfile.ZIP_STORED) as apk:
        apk.write(so, f"lib/arm64-v8a/{LIB_NAME}")
        apk.writestr(ASSETS + RESOURCES_LIST, NEWLINE.join(name for name, _ in files) + NEWLINE)
        apk.writestr(
            ASSETS + MODS_LIST,
            NEWLINE.join(p.relative_to(builtins).as_posix() for p in packages) + NEWLINE,
        )
        for name, path in files:
            apk.write(path, f"assets/resources/{name}")
        for package in packages:
            name = package.relative_to(builtins).as_posix()
            apk.write(package, f"assets/native-mods/{name}")
    aligned = work / "aligned.apk"
    run([str(tools / "zipalign.exe"), "-f", "-p", "4", str(unsigned), str(aligned)])
    keystore = ANDROID / "debug.keystore"
    if not keystore.is_file():
        print("creating pack/android/debug.keystore")
        run(
            [
                "keytool", "-genkeypair",
                "-keystore", str(keystore),
                "-storepass", "android",
                "-keypass", "android",
                "-alias", "sunrise",
                "-keyalg", "RSA",
                "-keysize", "2048",
                "-validity", "10000",
                "-dname", "CN=Sunrise",
            ]
        )
    final = apk_path(out, release)
    if final.exists():
        final.unlink()
    run(
        [
            str(tools / "apksigner.bat"),
            "sign",
            "--ks", str(keystore),
            "--ks-pass", "pass:android",
            "--key-pass", "pass:android",
            "--out", str(final),
            str(aligned),
        ]
    )
    print(f"{final} ({final.stat().st_size / 1e6:.0f} MB)")
    shutil.rmtree(work, ignore_errors=True)
    return final


def default_resources() -> Path:
    root = ROOT / ".release/.minerust/.local" / GAME_FILES
    found = sorted(
        (p for p in root.glob("*") if (p / "sunrise-resources.json").is_file()),
        key=lambda p: p.name,
    )
    if not found:
        raise SystemExit(f"no prepared game files under {root}: prepare them on the PC first")
    return found[-1]


def main() -> None:
    parser = argparse.ArgumentParser(description="Build the Android package of the modpack.")
    parser.add_argument("--resources", type=Path, help="the prepared game files to ship")
    parser.add_argument("--out", type=Path, default=PACK / "output/android")
    parser.add_argument("--release", action="store_true", help="build the optimized game")
    parser.add_argument("--no-reset", action="store_true", help="reuse the source tree as it is")
    parser.add_argument("--skip-build", action="store_true", help="reuse the built .so")
    args = parser.parse_args()

    pack = pack_script()
    profile = pack.tomllib.loads(PROFILE.read_text(encoding="utf-8"))
    src = (ROOT / profile["game"]["source"]).resolve()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    env = toolchain_env()

    resources = (args.resources or default_resources()).resolve()
    files = source_files(resources)
    version = resources_version(files)
    print(f"game files: {resources} ({len(files)} files, version {version})")

    if not args.skip_build:
        prepare(pack, not args.no_reset)
        so = build_so(src, args.release, version, env)
    else:
        so = src / "target" / TARGET / ("release" if args.release else "debug") / LIB_NAME
        if not so.is_file():
            raise SystemExit(f"no {so}: build it first")

    builtins = out / "native-mods"
    stage_builtins(src, builtins, env)
    assemble(out, so, resources, files, builtins, args.release)

    (out / "build-manifest.json").write_text(
        json.dumps(
            {
                "resources": str(resources),
                "resources_version": version,
                "files": len(files),
                "package": PACKAGE,
                "abi": TARGET,
            },
            indent=2,
        )
        + "\n",
        encoding="utf-8",
    )


if __name__ == "__main__":
    main()
