#!/usr/bin/env python3
"""Single-tree Sunrise modpack build.

The game source in `../.src` is a disposable workspace: every build resets it to
whatever commit is currently checked out there, copies mod sources from
`../mods` into it, applies native mixin output back into the source tree, builds
sunrise-official and stages builtins. Mods' own `[native].sunrise` pins are
ignored: they are applied to the source revision that git has checked out, and
any incompatibility is a hard error. The source checkout itself is never copied
as a whole.
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import tomllib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PACK = ROOT / "pack"
CACHE = PACK / "cache"
PROFILE = PACK / "profile.toml"

# Target module -> real source file. The horizon tool gets a tiny workspace with
# copies of only these files, so it never stages the whole game source.
PACKAGE_DIRS = {
    "sunrise_client_gameplay": "sunrise-client-gameplay",
}

TARGET_FILES = {
    "sunrise_client_gameplay::game::native_hooks::render_frame_pre": (
        "crates/sunrise-client-gameplay/src/game/native_hooks/render_frame_pre.rs"
    ),
    "sunrise_client_gameplay::game::client_side::options": (
        "crates/sunrise-client-gameplay/src/game/interface/options.rs"
    ),
    "sunrise_client_gameplay::game::client_side::debug_keys": (
        "crates/sunrise-client-gameplay/src/game/interface/debug_keys.rs"
    ),
    "sunrise_client_gameplay::game::client_side::perspective": (
        "crates/sunrise-client-gameplay/src/game/interface/perspective.rs"
    ),
    "sunrise_client_gameplay::game::client_side::native_client_input": (
        "crates/sunrise-client-gameplay/src/game/interface/native_client_input.rs"
    ),
    "sunrise_client_gameplay::game::native_hooks::client_tick_post": (
        "crates/sunrise-client-gameplay/src/game/native_hooks/client_tick_post.rs"
    ),
    "sunrise_client_gameplay::game::client_side::sculk": (
        "crates/sunrise-client-gameplay/src/game/blocks/sculk.rs"
    ),
    "sunrise_client_gameplay::game::client_side::render_tick": (
        "crates/sunrise-client-gameplay/src/game/interface/render_tick.rs"
    ),
    "sunrise_client_gameplay::game::runtime::window_handler": (
        "crates/sunrise-client-gameplay/src/game/runtime/window_handler.rs"
    ),
}

# A mod folder whose name ends in one of these belongs to one package only (`touch_android` to
# the Android one), so the PC build leaves it out and `pack/build-android.py` asks for it.
PACKAGE_ONLY_SUFFIXES = ("-android", "_android")

def q(value: object) -> str:
    return json.dumps(str(value), ensure_ascii=False)


def run(cmd: list[str], cwd: Path | None = None, check: bool = True) -> subprocess.CompletedProcess:
    print("$", " ".join(str(c) for c in cmd), flush=True)
    proc = subprocess.run(cmd, cwd=cwd, text=True)
    if check and proc.returncode != 0:
        raise SystemExit(f"command failed with {proc.returncode}: {cmd}")
    return proc


def source_revision(src: Path) -> str:
    """The upstream revision is whatever git has checked out in `src`."""
    proc = subprocess.run(
        ["git", "rev-parse", "HEAD"],
        cwd=src,
        text=True,
        capture_output=True,
        check=True,
    )
    return proc.stdout.strip()


def copy_mod(src: Path, dst: Path) -> None:
    if dst.exists():
        shutil.rmtree(dst)
    shutil.copytree(src, dst, ignore=shutil.ignore_patterns(".git", "target", "Cargo.lock"))


def write_builtin_manifest(src: Path, dst: Path) -> dict:
    data = tomllib.loads((src / "sunrise-mod.toml").read_text(encoding="utf-8"))
    lines = [
        f'id = {q(data["id"])}',
        f'name = {q(data["name"])}',
        f'version = {q(data["version"])}',
    ]
    for key in ("description", "authors", "license", "credits", "homepage"):
        if key in data:
            value = data[key]
            if isinstance(value, list):
                lines.append(f"{key} = [{', '.join(q(v) for v in value)}]")
            else:
                lines.append(f"{key} = {q(value)}")
    lines.append(f'side = {q(data.get("side", "client"))}')
    lines.append("builtin = true")
    (dst / "sunrise-mod.toml").write_text("\n".join(lines) + "\n", encoding="utf-8")
    return data


def toml_value(value: object) -> str:
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, (int, float)):
        return str(value)
    if isinstance(value, str):
        return q(value)
    if isinstance(value, list):
        return "[" + ", ".join(toml_value(item) for item in value) + "]"
    if isinstance(value, dict):
        return "{ " + ", ".join(f"{key} = {toml_value(item)}" for key, item in value.items()) + " }"
    raise TypeError(value)


def write_builtin_cargo(name: str, src: Path, dst: Path) -> None:
    upstream = tomllib.loads((src / "Cargo.toml").read_text(encoding="utf-8"))
    package = upstream.get("package", {})
    lib_name = package.get("name", name).replace("-", "_")
    deps = []
    for dep, spec in upstream.get("dependencies", {}).items():
        if dep == "sunrise-mod-api":
            deps.append('sunrise-mod-api = { path = "../../../crates/sunrise-mod-api" }')
        elif isinstance(spec, dict) and "path" in spec:
            deps.append(f'{dep} = {{ path = "../../../third_party/{dep}" }}')
        else:
            deps.append(f"{dep} = {toml_value(spec)}")
    lines = [
        "[package]",
        f'name = {q(package.get("name", name))}',
        f'version = {q(package.get("version", "0.0.0"))}',
        'edition = "2024"',
        'rust-version = "1.95"',
        'license = "MIT"',
        "publish = false",
        "",
        "[lib]",
        f'name = {q(lib_name)}',
        'path = "src/lib.rs"',
        "",
        "[dependencies]",
        *deps,
        "",
        "[lints]",
        "workspace = true",
    ]
    (dst / "Cargo.toml").write_text("\n".join(lines) + "\n", encoding="utf-8")


def append_builtin_entry(lib: Path) -> None:
    text = lib.read_text(encoding="utf-8")
    if "MANIFEST_TOML" in text and "pub fn mod_hooks" in text:
        return
    text += (
        '\n\npub const MANIFEST_TOML: &str = include_str!("../sunrise-mod.toml");\n'
        "pub fn mod_hooks() -> Box<dyn mod_api::Hooks> {\n"
        "    hooks()\n"
        "}\n"
    )
    lib.write_text(text, encoding="utf-8")


def patch_client_gameplay_cargo(src: Path, crates: list[tuple[str, str]]) -> None:
    path = src / "crates/sunrise-client-gameplay/Cargo.toml"
    lines = path.read_text(encoding="utf-8").splitlines()
    out = []
    inserted = False
    for line in lines:
        out.append(line)
        if line.strip() == "[dependencies]" and not inserted:
            for crate, folder in crates:
                out.append(f'{crate} = {{ path = "../../extras/mods/{folder}" }}')
            inserted = True
    path.write_text("\n".join(out) + "\n", encoding="utf-8")


def patch_official_cargo(src: Path, crates: list[tuple[str, str]]) -> None:
    path = src / "crates/sunrise-official/Cargo.toml"
    text = path.read_text(encoding="utf-8")
    lines = text.splitlines()
    out = []
    inserted = False
    for line in lines:
        out.append(line)
        if line.strip() == "[dependencies]" and not inserted:
            out.append("# Injected by pack/build.py")
            for crate, folder in crates:
                out.append(f'{crate} = {{ path = "../../extras/mods/{folder}" }}')
            inserted = True
    text = "\n".join(out) + "\n"
    path.write_text(text, encoding="utf-8")


# Upstream stages built-in packages with `pack.png` (a resource pack's icon) and no
# `icon.png`, so every built-in mod loses its mod icon: the game's own Mods list keeps
# only whether a package has one, and SunnyMods' fallback reads `icon.png` back out of
# the staged package. Staging `icon.png` instead also has `stage-builtins` validate it
# (`Package::read` refuses a non-square or oversized icon) as it copies the package.
STAGED_BUILTIN_FILES = 'const BUILTIN_PACKAGE_FILES: [&str; 2] = ["sunrise-mod.toml", "pack.png"];'
PATCHED_BUILTIN_FILES = 'const BUILTIN_PACKAGE_FILES: [&str; 2] = ["sunrise-mod.toml", "icon.png"];'


def patch_builtin_package_files(src: Path) -> None:
    """Stage each built-in mod's `icon.png` with its package (`src/xtask` staging list)."""
    path = src / "xtask/src/main.rs"
    text = path.read_text(encoding="utf-8")
    if PATCHED_BUILTIN_FILES in text:
        return
    if STAGED_BUILTIN_FILES not in text:
        raise SystemExit(
            f"{path}: expected `{STAGED_BUILTIN_FILES}` to patch the staged built-in files"
        )
    path.write_text(text.replace(STAGED_BUILTIN_FILES, PATCHED_BUILTIN_FILES), encoding="utf-8")


def tool_manifest(mod: dict, src: Path, out: Path, horizon_revision: str) -> None:
    native = mod["native"]
    if out.exists():
        shutil.rmtree(out)
    out.mkdir(parents=True)
    lines = [
        "[mod]",
        f'id = {q(mod["id"])}',
        f'version = {q(mod["version"])}',
        "",
        "[compatibility]",
        f"horizon_revision = {q(horizon_revision)}",
        "",
    ]
    for row in native.get("mixin", []):
        lines.append("[[injection]]")
        for key, value in row.items():
            if isinstance(value, str):
                if key == "helper":
                    source = src / value
                    target = out / value
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_text(source.read_text(encoding="utf-8"), encoding="utf-8")
                lines.append(f"{key} = {q(value)}")
            elif isinstance(value, bool):
                lines.append(f"{key} = {str(value).lower()}")
            elif isinstance(value, list):
                items = []
                for item in value:
                    if isinstance(item, dict):
                        parts = []
                        for k, v in item.items():
                            parts.append(f"{k} = {q(v)}")
                        items.append("{" + ", ".join(parts) + "}")
                    else:
                        items.append(q(item))
                lines.append(f'{key} = [{", ".join(items)}]')
            else:
                raise TypeError((key, value))
        lines.append("")

    modules = []
    for row in native.get("module", []):
        module = dict(row)
        modules.append(module)
        source = src / row["source"]
        target = out / row["source"]
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(source.read_text(encoding="utf-8"), encoding="utf-8")
    if modules:
        lines.append("")
        for row in modules:
            lines.append("[[module]]")
            for key, value in row.items():
                lines.append(f"{key} = {q(value)}")
            lines.append("")
    (out / "horizon-mixin.toml").write_text("\n".join(lines), encoding="utf-8")


def module_stub(module_path: str) -> tuple[str, Path, Path]:
    crate, *parts = module_path.split("::")
    package_dir = PACKAGE_DIRS.get(crate, crate)
    crate_dir = CACHE / "mixin-workspace/crates" / package_dir
    src = crate_dir / "src"
    src.mkdir(parents=True, exist_ok=True)
    (crate_dir / "Cargo.toml").write_text(
        "[package]\n"
        f'name = {q(crate)}\n'
        'version = "0.0.0"\n'
        'edition = "2024"\n\n'
        "[features]\ndefault = [\"client\"]\nclient = []\n\n"
        '[lib]\npath = "src/lib.rs"\n',
        encoding="utf-8",
    )
    (src / "lib.rs").write_text("pub mod game;\n", encoding="utf-8")

    parents: list[Path] = []
    for i in range(len(parts)):
        mod = parts[i]
        rel = Path(*parts[: i + 1])
        file = src / rel.parent / f"{mod}.rs"
        file.parent.mkdir(parents=True, exist_ok=True)
        existing = file.read_text(encoding="utf-8") if file.exists() else ""
        if i + 1 < len(parts):
            p = parts[i + 1]
            line = f"pub mod {p};"
            if line not in existing.splitlines():
                existing += line + "\n"
        file.write_text(existing, encoding="utf-8")
        parents.append(file)
    return crate, parents[0], parents[-1]


def apply_mixins(
    src: Path,
    mods: list[tuple[dict, Path]],
    profile: dict,
    revision: str,
) -> None:
    if not mods:
        return

    ws = CACHE / "mixin-workspace"
    applied = CACHE / "mixin-applied"
    mixin_root = CACHE / "mixins"
    for path in (ws, applied, mixin_root):
        if path.exists():
            shutil.rmtree(path)
    (ws / "crates").mkdir(parents=True)

    members = sorted(
        {PACKAGE_DIRS.get(m, m) for m in {p.split("::")[0] for p in TARGET_FILES}}
    )
    (ws / "Cargo.toml").write_text(
        "[workspace]\nmembers = ["
        + ", ".join(q(f"crates/{m}") for m in members)
        + "]\nresolver = \"2\"\n",
        encoding="utf-8",
    )
    (ws / "Cargo.lock").write_text(
        "# Generated by pack/build.py\nversion = 4\n"
        + "".join(f'\n[[package]]\nname = {q(m)}\nversion = "0.0.0"\n' for m in members),
        encoding="utf-8",
    )
    (ws / ".horizon-revision").write_text(revision, encoding="utf-8")

    for module_path, real_file in TARGET_FILES.items():
        crate, first, last = module_stub(module_path)
        shutil.copy2(src / real_file, last)

    support_files: set[str] = set()
    for mod, mod_src in mods:
        tool_manifest(mod, mod_src, mixin_root / mod["id"], revision)
        for row in mod["native"].get("module", []):
            support_files.add(row["file"])

    cfg = profile.get("mixins", {}).get("cfg", [])
    features_of = profile.get("mixins", {}).get("features_of")
    cmd = [
        str(ROOT / profile.get("mixins", {}).get("tool", "pack/tools/horizon-mixins.exe")),
        "apply",
        "--workspace", str(ws),
        "--mods", str(mixin_root),
        "--out", str(applied),
    ]
    for option in cfg:
        cmd += ["--cfg", option]
    if features_of:
        cmd += ["--features-of", features_of]
    run(cmd)

    # Copy only patched target files back; no full source copy is staged.
    for module_path, real_file in TARGET_FILES.items():
        crate, first, last = module_stub(module_path)
        patched = applied / last.relative_to(ws)
        (src / real_file).write_bytes(patched.read_bytes())

    # Append generated support modules to the real source files. Their workspace
    # copies are stubs holding only the module declarations; the tool appends the
    # generated module after them, so copy just that suffix back.
    for rel in sorted(support_files):
        stub = ws / rel
        patched = applied / rel
        if not (stub.exists() and patched.exists()):
            continue
        stub_lines = stub.read_text(encoding="utf-8").splitlines()
        patched_lines = patched.read_text(encoding="utf-8").splitlines()
        extra = patched_lines[len(stub_lines):]
        if extra:
            real = src / rel
            real.parent.mkdir(parents=True, exist_ok=True)
            with real.open("a", encoding="utf-8") as f:
                f.write("\n".join(extra) + "\n")


def discover_mods(include_package_only: bool = False) -> list[tuple[str, str, Path, dict]]:
    """Every directory in mods/ with a sunrise-mod.toml, sorted by mod id.

    Mods for one package only (`PACKAGE_ONLY_SUFFIX`) are skipped unless asked for.
    """
    found = []
    for mod_src in sorted((ROOT / "mods").iterdir()):
        manifest = mod_src / "sunrise-mod.toml"
        if not manifest.is_file():
            continue
        data = tomllib.loads(manifest.read_text(encoding="utf-8"))
        if mod_src.name.endswith(PACKAGE_ONLY_SUFFIXES) and not include_package_only:
            print(f"skipping {data['id']}: it belongs to another package")
            continue
        cargo = tomllib.loads((mod_src / "Cargo.toml").read_text(encoding="utf-8"))
        crate = cargo["package"]["name"]
        found.append((data["id"], crate, mod_src, data))
    return sorted(found, key=lambda item: item[0])


def main() -> None:
    parser = argparse.ArgumentParser(description="Build the Sunrise modpack.")
    parser.add_argument(
        "--release",
        action="store_true",
        help="build the optimized release profile and write the result to .release/",
    )
    args = parser.parse_args()

    profile = tomllib.loads(PROFILE.read_text(encoding="utf-8"))
    src = (ROOT / profile["game"]["source"]).resolve()
    base = source_revision(src)

    release = args.release
    cargo_profile = "release" if release else "debug"
    cargo_args = ["--release"] if release else []
    target = f"target/{cargo_profile}"

    print(f"resetting {src} to {base}")
    run(["git", "reset", "--hard", base], cwd=src)
    run(["git", "clean", "-fd"], cwd=src)  # never -x: keep target/ and caches

    crates: list[tuple[str, str]] = []
    native_mods: list[tuple[dict, Path]] = []
    mods = discover_mods()
    for mod_id, crate, mod_src, source_data in mods:
        print(f"adding {mod_id} from {mod_src}")
        mod_dir = src / "extras/mods" / mod_id
        copy_mod(mod_src, mod_dir)
        data = write_builtin_manifest(mod_src, mod_dir)
        write_builtin_cargo(crate, mod_src, mod_dir)
        append_builtin_entry(mod_dir / "src/lib.rs")
        crates.append((crate, mod_id))
        if data.get("native", {}).get("mixin"):
            native_mods.append((data, mod_src))

    patch_official_cargo(src, crates)
    patch_client_gameplay_cargo(src, crates)
    patch_builtin_package_files(src)
    apply_mixins(src, native_mods, profile, base)

    run(["cargo", "build", *cargo_args, "-p", "sunrise-official", "--bin", "sunrise-official"], cwd=src)
    run(
        ["cargo", "run", "-q", *cargo_args, "-p", "xtask", "--", "stage-builtins", "client", target],
        cwd=src,
    )

    output = ROOT / ".release" if release else PACK / "output"
    # Never wipe the output directory: it may hold files we did not produce
    # (e.g. a hand-placed launcher jar), so build over whatever is already there.
    output.mkdir(parents=True, exist_ok=True)
    shutil.copy2(src / target / "sunrise-official.exe", output / "sunrise-official.exe")
    shutil.copytree(
        src / target / "sunrise-native-mods",
        output / "sunrise-native-mods",
        dirs_exist_ok=True,
    )
    (output / "build-manifest.json").write_text(
        json.dumps(
            {
                "base": base,
                "profile": cargo_profile,
                "mods": [mod_id for mod_id, _, _, _ in mods],
                "crates": [name for name, _ in crates],
                "patched_modules": sorted(TARGET_FILES),
            },
            indent=2,
        ),
        encoding="utf-8",
    )
    print(f"built: {output}")


if __name__ == "__main__":
    main()
