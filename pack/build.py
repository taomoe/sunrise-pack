#!/usr/bin/env python3
"""Single-tree Sunrise modpack build: the PC game and the Android package.

The game source in `../.src` is a disposable workspace: every build resets it to
whatever commit is currently checked out there, fetches the mod repositories that
`../mods/mods.def` lists into `pack/cache/mods`, copies every mod source below
`../mods` and that cache into the workspace, applies native mixin output back into
the source tree, and then builds one of two targets.

    python pack/build.py                     # PC game, debug    -> .output/desktop-debug/
    python pack/build.py --release            # PC game, release  -> .output/desktop-release/
    python pack/build.py --android            # Android, debug    -> .output/debug.apk
    python pack/build.py --android --release  # Android, release  -> .output/release.apk

Mods' own `[native].sunrise` pins are ignored: they are applied to the source
revision that git has checked out, and any incompatibility is a hard error. The
source checkout itself is never copied as a whole.

The `[[jar]]` layers a mod lists (Create's own jar, for its models, textures and
the tags its recipes name) are fetched from Modrinth into `pack/cache/jars` and
staged where the game reads them (`jars/<sha512>.jar` beside the game, in the
APK's assets on Android), and every built-in manifest keeps its `[[jar]]` rows.

The Android target builds the game for `aarch64-linux-android` through
`crates/sunrise-android`, the NativeActivity `cdylib` that
`pack/android/android.patch` adds and `pack/android/crate/` carries. The game
files the PC build hands out beside the exe are not shipped beside the game on a
phone: they go into the APK's assets, and `sunrise-android` unpacks them into the
app's private folder on the first start. No Gradle and no Java:
`android.app.NativeActivity` is the activity, so the package is `aapt2 link` +
the `.so` and the assets + `zipalign` + `apksigner`.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import tomllib
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PACK = ROOT / "pack"
GAME = ROOT / ".src"
CACHE = PACK / "cache"
MODS_DIR = ROOT / "mods"
MODS_FILE = MODS_DIR / "mods.def"
MODS_CACHE = CACHE / "mods"
REPO_CACHE = CACHE / "repos"
ANDROID = PACK / "android"
# Every build output lands here, one directory or file per target and profile.
OUTPUT = ROOT / ".output"
# The pack's presets: shipped beside the game (the exe, `files/` on Android), never over
# a file that is already there, so a player's own settings and saves stay.
CONFIG = PACK / "config"
# The original Java jars the mods' `[[jar]]` layers name, by SHA-512. Downloaded once from
# Modrinth's CDN and kept across builds; the game reads them from `<home>/jars`.
JAR_CACHE = CACHE / "jars"
# The mixin scratch below is regenerated from the mods and the source on every build, so it is
# dropped once the build is done instead of growing between builds.
SCRATCH_CACHE = ("mixin-workspace", "mixin-applied", "mixins")
MODRINTH_API = "https://api.modrinth.com/v2"
JARS_LIST = "jars.list"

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
    "sunrise_client_gameplay::game::client_side::game_client": (
        "crates/sunrise-client-gameplay/src/game/game_client.rs"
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

# A mod folder named `_android` (and everything below it) belongs to the Android package only,
# so the PC build leaves it out and `--android` asks for it.
ANDROID_ONLY_DIR = "_android"

# Where the mixin tool lives and how it is called; the pack has no per-checkout settings.
MIXIN_TOOL = PACK / "tools/horizon-mixins.exe"
MIXIN_FEATURES_OF = "sunrise_client_gameplay"
MIXIN_CFG = ('feature="client"',)

# The target is the phone's own, with one change: Rust's built-in Android targets turn
# `thread_local!` into one `pthread_key_create` slot each, and bionic allows 128 of them, so a
# game of this size aborts with "out of TLS keys" as soon as the server side starts using its
# own. `pack/android/<TARGET>.json` is the built-in spec with native TLS enabled instead, which
# costs a `-Z build-std` and the emutls runtime the NDK ships. It keeps the built-in target's
# name so that crates with `[target.aarch64-linux-android.dependencies]` still resolve.
TARGET = "aarch64-linux-android"
TARGET_SPEC = ANDROID / f"{TARGET}.json"
API = 26
PACKAGE = "top.taomoe.minerust"
LIB_NAME = "libsunrise_android.so"
ASSETS = "assets/"
RESOURCES_LIST = "resources.list"
MODS_LIST = "native-mods.list"
PRESETS_LIST = "presets.list"
NEWLINE = chr(10)

# Beside the game on a PC; below `.local/` of the game folder on a phone (launch_options.rs).
GAME_FILES = "sunrise-client"
# Where the game prepares its files on first start, newest wins: the outputs of this script, the
# game folder kept beside the workspace, and the two places earlier builds wrote to.
RESOURCE_ROOTS = (OUTPUT, ROOT / ".game", ROOT / ".release", PACK / ".output", PACK / "output")


# `--low`: every step runs at below-normal priority with half the cores, so a build leaves the
# machine usable for whatever else is running on it.
LOW = False
BELOW_NORMAL_PRIORITY_CLASS = 0x00004000


def q(value: object) -> str:
    return json.dumps(str(value), ensure_ascii=False)


def use_low() -> None:
    """`--low`: a lower priority for every child, and half the cores for cargo."""
    global LOW
    LOW = True
    jobs = max(1, (os.cpu_count() or 2) // 2)
    os.environ.setdefault("CARGO_BUILD_JOBS", str(jobs))
    os.environ.setdefault("NUM_JOBS", str(jobs))
    os.environ.setdefault("CMAKE_BUILD_PARALLEL_LEVEL", str(jobs))
    print(f"low: below-normal priority, {jobs} job(s)")


def nice_child() -> None:
    """The child's own `nice`, run between fork and exec on Unix."""
    os.nice(10)


def spawn_options() -> dict:
    """How every step is started: a bit lower, when `--low` asked for it."""
    if not LOW:
        return {}
    if os.name == "nt":
        return {"creationflags": BELOW_NORMAL_PRIORITY_CLASS}
    return {"preexec_fn": nice_child}


def run(
    cmd: list[str],
    cwd: Path | None = None,
    env: dict | None = None,
    check: bool = True,
) -> subprocess.CompletedProcess:
    print("$", " ".join(str(c) for c in cmd), flush=True)
    proc = subprocess.run(cmd, cwd=cwd, env=env, text=True, **spawn_options())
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
    for jar in data.get("jar", []):
        lines.append("")
        lines.append("[[jar]]")
        lines.append(f'id = {q(jar["id"])}')
        lines.append(f'version = {q(jar["version"])}')
        lines.append(f'sha512 = {q(jar["sha512"])}')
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
            inner = (src / spec["path"]).resolve()
            try:
                relative = inner.relative_to(src.resolve()).as_posix()
            except ValueError:
                deps.append(f'{dep} = {{ path = "../../../third_party/{dep}" }}')
            else:
                deps.append(f'{dep} = {{ path = {q(relative)} }}')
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


def patch_crates(src: Path, crates: list[tuple[str, str]]) -> None:
    """Every patch the game's own Cargo files and staging list need for the built-in mods."""
    patch_official_cargo(src, crates)
    patch_client_gameplay_cargo(src, crates)
    patch_builtin_package_files(src)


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

    cfg = MIXIN_CFG
    features_of = MIXIN_FEATURES_OF
    cmd = [
        str(MIXIN_TOOL),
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


def mod_repos() -> list[str]:
    """The links `mods/mods.def` lists, one repository (and one mod) per line."""
    if not MODS_FILE.is_file():
        return []
    links = []
    for line in MODS_FILE.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if line and not line.startswith("#"):
            links.append(line)
    return links


def split_repo_url(url: str) -> tuple[str, str]:
    """`https://github.com/o/r/tree/ref/dir` -> (`https://github.com/o/r`, `ref/dir`)."""
    match = re.match(
        r"^(https?://(?:www\.)?github\.com/[^/]+/[^/?#]+?)(?:\.git)?/tree/([^#?]+)$",
        url,
    )
    if not match:
        return url, ""
    return match.group(1), match.group(2).strip("/")


def repo_key(url: str) -> str:
    cleaned = re.sub(r"^[a-z+]+://", "", url).rstrip("/").removesuffix(".git")
    return re.sub(r"[^A-Za-z0-9._-]+", "_", cleaned)


def mod_dir(url: str, subdir: str) -> str:
    """Where the mod lands in `pack/cache/mods`: the tree folder, or the repository name."""
    name = (subdir or url.rstrip("/").rsplit("/", 1)[-1].removesuffix(".git")).strip("/")
    if not name or "\\" in name or any(part in ("", ".", "..") for part in name.split("/")):
        raise SystemExit(f"mods.def: bad folder {name!r} for {url}")
    return name


def git_out(repo: Path, *args: str) -> str | None:
    proc = subprocess.run(
        ["git", "-C", str(repo), *args],
        text=True,
        capture_output=True,
    )
    return proc.stdout.strip() if proc.returncode == 0 else None


def has_commit(repo: Path, commit: str) -> bool:
    proc = subprocess.run(
        ["git", "-C", str(repo), "cat-file", "-e", f"{commit}^{{commit}}"],
        capture_output=True,
    )
    return proc.returncode == 0


def remove_tree(path: Path) -> None:
    """Delete a directory, clearing the read-only bit git sets on its pack files."""
    def retry(func, target, _excinfo):
        os.chmod(target, 0o700)
        func(target)

    shutil.rmtree(path, onerror=retry)


SHA = re.compile(r"^[0-9a-f]{7,40}$")


def remote_tree(url: str) -> tuple[str | None, str | None, dict[str, str]]:
    """`git ls-remote --symref`: the HEAD commit, default branch and every ref, no objects."""
    proc = subprocess.run(
        ["git", "ls-remote", "--symref", url],
        text=True,
        capture_output=True,
    )
    if proc.returncode != 0:
        raise SystemExit(f"mods.def: cannot read {url}: {proc.stderr.strip()}")
    head = None
    default = None
    refs: dict[str, str] = {}
    for line in proc.stdout.splitlines():
        if line.startswith("ref: "):
            name = line[5:].split("	")[0]
            if name.startswith("refs/heads/"):
                default = name[len("refs/heads/"):]
            continue
        sha, _, name = line.partition("	")
        if name == "HEAD":
            head = sha
        elif name.startswith("refs/heads/"):
            refs[name[len("refs/heads/"):]] = sha
        elif name.startswith("refs/tags/"):
            tag = name[len("refs/tags/"):]
            if tag.endswith("^{}"):
                refs[tag[:-3]] = sha
            elif tag not in refs:
                refs[tag] = sha
    return head, default, refs


def tree_target(url: str, subpath: str, remote: tuple[str | None, str | None, dict[str, str]]) -> tuple[str, str, str | None]:
    """(commit, folder below it, ref to fetch by) for a `/tree/<ref>[/<dir>]` link."""
    parts = [part for part in subpath.split("/") if part]
    if parts and SHA.fullmatch(parts[0]):
        return parts[0], "/".join(parts[1:]), None
    _, _, refs = remote
    for i in range(len(parts), 0, -1):
        ref = "/".join(parts[:i])
        if ref in refs:
            return refs[ref], "/".join(parts[i:]), ref
    raise SystemExit(f"mods.def: {url}: no branch, tag or commit named {subpath!r}")


def sync_mods() -> None:
    """One shallow clone per repository; only commits the cache lacks are fetched."""
    links = mod_repos()
    groups: dict[str, list[str]] = {}
    for url in links:
        clone_url, _ = split_repo_url(url)
        groups.setdefault(clone_url, []).append(url)
    MODS_CACHE.mkdir(parents=True, exist_ok=True)
    REPO_CACHE.mkdir(parents=True, exist_ok=True)
    kept_repos: set[Path] = set()
    kept_mods: set[Path] = set()
    for clone_url, urls in groups.items():
        repo = (REPO_CACHE / repo_key(clone_url)).resolve()
        kept_repos.add(repo)
        if (repo / ".git").is_dir() and git_out(repo, "remote", "get-url", "origin") != clone_url:
            remove_tree(repo)
        if not (repo / ".git").is_dir():
            shutil.rmtree(repo, ignore_errors=True)
            print(f"cloning {clone_url}")
            run(["git", "clone", "--quiet", "--depth=1", clone_url, str(repo)])
        remote = None
        fetched: set[str] = set()
        for url in urls:
            _, subpath = split_repo_url(url)
            if not subpath:
                if remote is None:
                    remote = remote_tree(clone_url)
                tip, subdir, ref = remote[0], "", remote[1]
                if not tip:
                    raise SystemExit(f"mods.def: {clone_url}: it has no HEAD")
            else:
                first = subpath.split("/", 1)[0]
                if SHA.fullmatch(first):
                    tip, subdir, ref = first, subpath[len(first):].strip("/"), None
                else:
                    if remote is None:
                        remote = remote_tree(clone_url)
                    tip, subdir, ref = tree_target(url, subpath, remote)
            if not has_commit(repo, tip):
                source = ref or tip
                if source not in fetched:
                    print(f"fetching {source} for {clone_url}")
                    run(["git", "-C", str(repo), "fetch", "--quiet", "--depth=1", "origin", source])
                    fetched.add(source)
                if not has_commit(repo, tip):
                    raise SystemExit(f"mods.def: {url}: cannot fetch {source}")
            if git_out(repo, "rev-parse", "HEAD") != tip:
                run(["git", "-C", str(repo), "checkout", "--quiet", "--detach", tip])
            scope = repo / subdir if subdir else repo
            manifests = [
                path
                for path in scope.rglob("sunrise-mod.toml")
                if not any(
                    part == "target" or part.startswith(".")
                    for part in path.relative_to(scope).parts
                )
            ]
            if len(manifests) != 1:
                raise SystemExit(
                    f"mods.def: {url}: expected exactly one sunrise-mod.toml, "
                    f"found {len(manifests)}"
                )
            mod_src = manifests[0].parent
            dest = (MODS_CACHE / mod_dir(clone_url, subdir)).resolve()
            kept_mods.add(dest)
            copy_mod(mod_src, dest)
            print(f"mod source: {dest.relative_to(MODS_CACHE)} <- {url} at {tip[:12]}")
    for repo in sorted(REPO_CACHE.iterdir()):
        if repo.is_dir() and repo.resolve() not in kept_repos:
            remove_tree(repo)
    for manifest in list(MODS_CACHE.rglob("sunrise-mod.toml")):
        if manifest.parent.resolve() not in kept_mods:
            remove_tree(manifest.parent)
    for cache in (MODS_CACHE, REPO_CACHE):
        for path in sorted((path for path in cache.rglob("*") if path.is_dir()), reverse=True):
            try:
                path.rmdir()
            except OSError:
                pass


def discover_mods(include_package_only: bool = False) -> list[tuple[str, str, Path, dict]]:
    """Every directory below mods/ and pack/cache/mods with a sunrise-mod.toml, by mod id.

    A mod may sit at any depth (`mods/create-sunrise/create`), and its own folder is
    the one holding the manifest. Mods below an `_android` folder are skipped unless
    asked for: they are built into the Android package only. The repositories
    `mods/mods.def` lists are fetched into `pack/cache/mods` before this scan.
    """
    found = []
    seen: dict[str, Path] = {}
    for root in (MODS_DIR, MODS_CACHE):
        if not root.is_dir():
            continue
        for manifest in sorted(root.rglob("sunrise-mod.toml")):
            mod_src = manifest.parent
            parts = mod_src.relative_to(root).parts
            if any(part == "target" or part.startswith(".") for part in parts):
                continue
            data = tomllib.loads(manifest.read_text(encoding="utf-8"))
            if data["id"] in seen:
                raise SystemExit(
                    f"duplicate mod id {data['id']}: {seen[data['id']]} and {mod_src}"
                )
            seen[data["id"]] = mod_src
            if ANDROID_ONLY_DIR in parts and not include_package_only:
                print(f"skipping {data['id']}: it is built into the Android package only")
                continue
            cargo = tomllib.loads((mod_src / "Cargo.toml").read_text(encoding="utf-8"))
            crate = cargo["package"]["name"]
            found.append((data["id"], crate, mod_src, data))
    return sorted(found, key=lambda item: item[0])


def install_mods(
    src: Path,
    include_package_only: bool,
) -> tuple[list[tuple[str, str]], list[tuple[dict, Path]]]:
    """Copy the built-in mods into `extras/mods` and make them crates of the source tree."""
    crates: list[tuple[str, str]] = []
    native_mods: list[tuple[dict, Path]] = []
    for mod_id, crate, mod_src, source_data in discover_mods(include_package_only):
        print(f"adding {mod_id} from {mod_src}")
        mod_dir = src / "extras/mods" / mod_id
        copy_mod(mod_src, mod_dir)
        data = write_builtin_manifest(mod_src, mod_dir)
        write_builtin_cargo(crate, mod_src, mod_dir)
        append_builtin_entry(mod_dir / "src/lib.rs")
        crates.append((crate, mod_id))
        if data.get("native", {}).get("mixin"):
            native_mods.append((data, mod_src))
    return crates, native_mods



def sha512_of(path: Path) -> str:
    digest = hashlib.sha512()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()


def mod_jars(include_package_only: bool = False) -> list[tuple[str, dict]]:
    """Every `[[jar]]` layer the discovered mods list, one per hash."""
    jars: dict[str, dict] = {}
    for _, _, _, data in discover_mods(include_package_only):
        for entry in data.get("jar", []):
            jars.setdefault(entry["sha512"], entry)
    return sorted(jars.items())


def fetch_jar(sha512: str) -> Path:
    """The pinned jar in `pack/cache/jars`, downloaded from Modrinth the first time.

    The manifest names no URL, only the exact file's SHA-512: Modrinth's
    `/version_files` answers with the version that holds that file.
    """
    dest = JAR_CACHE / f"{sha512}.jar"
    if dest.is_file() and sha512_of(dest) == sha512:
        return dest
    JAR_CACHE.mkdir(parents=True, exist_ok=True)
    print(f"resolving jar {sha512[:16]} on Modrinth")
    url = f"{MODRINTH_API}/version_files"
    body = json.dumps({"hashes": [sha512], "algorithm": "sha512"}).encode()
    request = urllib.request.Request(
        url, data=body, headers={"Content-Type": "application/json"}
    )
    try:
        with urllib.request.urlopen(request) as response:
            versions = json.loads(response.read())
    except OSError as error:
        raise SystemExit(
            f"{sha512}: cannot ask Modrinth for the jar ({error}); "
            f"put it at {dest} by hand and build again"
        )
    files = [
        file
        for version in versions.values()
        for file in version.get("files", [])
        if file.get("hashes", {}).get("sha512") == sha512
        and str(file.get("url", "")).startswith("https://cdn.modrinth.com/")
    ]
    if not files:
        raise SystemExit(f"{sha512}: no Modrinth version holds this jar")
    partial = dest.with_suffix(".part")
    print(f"downloading {files[0]['filename']} ({files[0]['url']})")
    digest = hashlib.sha512()
    with urllib.request.urlopen(files[0]["url"]) as response, partial.open("wb") as out:
        for block in iter(lambda: response.read(1 << 20), b""):
            digest.update(block)
            out.write(block)
    if digest.hexdigest() != sha512:
        partial.unlink(missing_ok=True)
        raise SystemExit(f"{files[0]['url']}: downloaded file is not {sha512}")
    partial.replace(dest)
    return dest


def jar_files(include_package_only: bool = False) -> list[tuple[str, Path]]:
    """The jars the discovered mods layer, fetched into the cache: (sha512, path)."""
    return [(sha512, fetch_jar(sha512)) for sha512, _ in mod_jars(include_package_only)]


def stage_jars(jars: list[tuple[str, Path]], destination: Path) -> None:
    """Copy the jars to where the game reads them: `<home>/jars/<sha512>.jar`."""
    if not jars:
        return
    destination.mkdir(parents=True, exist_ok=True)
    for sha512, path in jars:
        target = destination / f"{sha512}.jar"
        if target.is_file() and sha512_of(target) == sha512:
            continue
        shutil.copy2(path, target)
    print(f"staged {len(jars)} jar layer(s) in {destination}")


def config_files() -> list[tuple[str, Path]]:
    """`pack/config`, by the name each file takes below the game folder."""
    if not CONFIG.is_dir():
        return []
    return [
        (path.relative_to(CONFIG).as_posix(), path)
        for path in sorted(CONFIG.rglob("*"))
        if path.is_file()
    ]


def seed_config(output: Path) -> list[str]:
    """Lay the pack's presets out beside the game, skipping files already there."""
    seeded = []
    for name, path in config_files():
        target = output / name
        if target.exists():
            continue
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(path, target)
        seeded.append(name)
    return seeded


# ---------------------------------------------------------------------------------------------
# The PC game
# ---------------------------------------------------------------------------------------------


def build_desktop(args: argparse.Namespace) -> None:
    src = GAME
    base = source_revision(src)

    cargo_profile = "release" if args.release else "debug"
    cargo_args = ["--release"] if args.release else []
    target = f"target/{cargo_profile}"

    if not args.no_reset:
        print(f"resetting {src} to {base}")
        run(["git", "reset", "--hard", base], cwd=src)
        run(["git", "clean", "-fd"], cwd=src)  # never -x: keep target/ and caches

    sync_mods()
    crates, native_mods = install_mods(src, include_package_only=False)
    patch_crates(src, crates)
    apply_mixins(src, native_mods, base)

    run(["cargo", "build", *cargo_args, "-p", "sunrise-official", "--bin", "sunrise-official"], cwd=src)
    run(
        ["cargo", "run", "-q", *cargo_args, "-p", "xtask", "--", "stage-builtins", "client", target],
        cwd=src,
    )

    output = OUTPUT / f"desktop-{cargo_profile}"
    # Never wipe the output directory: it may hold files we did not produce
    # (e.g. a hand-placed launcher jar, or the game files prepared by a first start),
    # so build over whatever is already there.
    output.mkdir(parents=True, exist_ok=True)
    shutil.copy2(src / target / "sunrise-official.exe", output / "sunrise-official.exe")
    shutil.copytree(
        src / target / "sunrise-native-mods",
        output / "sunrise-native-mods",
        dirs_exist_ok=True,
    )
    stage_jars(jar_files(include_package_only=False), output / "jars")
    seeded = seed_config(output)
    if seeded:
        print(f"seeded {len(seeded)} preset file(s): {', '.join(seeded)}")
    (output / "build-manifest.json").write_text(
        json.dumps(
            {
                "base": base,
                "profile": cargo_profile,
                "mods": [mod_id for _, mod_id in crates],
                "crates": [name for name, _ in crates],
                "patched_modules": sorted(TARGET_FILES),
            },
            indent=2,
        ),
        encoding="utf-8",
    )
    print(f"built: {output}")


# ---------------------------------------------------------------------------------------------
# The Android package
# ---------------------------------------------------------------------------------------------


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


def default_resources() -> Path:
    """The game files the PC build prepares on its first start (newest version wins)."""
    found: list[Path] = []
    for root in RESOURCE_ROOTS:
        for game in (root, *sorted(p for p in root.glob("*") if p.is_dir())):
            folder = game / ".minerust/.local" / GAME_FILES
            found += [
                p for p in folder.glob("*") if (p / "sunrise-resources.json").is_file()
            ]
    if not found:
        raise SystemExit(
            "no prepared game files under "
            + ", ".join(str(p) for p in RESOURCE_ROOTS)
            + ": run the game once on the PC first, or pass --resources"
        )
    return sorted(found, key=lambda p: p.name)[-1]


def prepare_android(src: Path, base: str, reset: bool) -> None:
    """The modpack steps, plus `pack/android/android.patch` and the `sunrise-android` crate."""
    if reset:
        print(f"resetting {src} to {base}")
        run(["git", "reset", "--hard", base], cwd=src)
        run(["git", "clean", "-fd"], cwd=src)

    crates, native_mods = install_mods(src, include_package_only=True)
    patch_crates(src, crates)
    # The port's patch goes on before the mod mixins: a mixin rewrites its target file with
    # plain LF line endings, and `git apply` then refuses the CRLF working tree it was
    # recorded against (the source checkout is on `core.autocrlf=true`). The mixin tool copies
    # its targets from here, so it sees the patched functions.
    print("applying pack/android/android.patch")
    run(["git", "apply", "--verbose", str(ANDROID / "android.patch")], cwd=src)
    apply_mixins(src, native_mods, base)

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
    else:
        # `android-activity` starts the game on `std::thread::spawn`'s thread, whose stack is
        # 2 MiB. An unoptimized build is far hungrier: `renderer_construction` alone asks for
        # 272 KiB, and the call chain that reaches it goes past the guard page at the prologue's
        # stack probe (`SIGSEGV` at `ldr xzr, [sp]`, `Cause: stack pointer is not in a rw map`).
        # One level of optimization keeps the frames small; debug assertions and symbols stay.
        env["CARGO_PROFILE_DEV_OPT_LEVEL"] = "1"
    run(cargo, cwd=src, env=env)
    profile = "release" if release else "debug"
    so = src / "target" / TARGET / profile / LIB_NAME
    strip(so, release)
    return so


def strip(so: Path, release: bool) -> None:
    """The library links with its symbols; the package needs most of them.

    A debug build keeps its symbol table on purpose — no line tables, but `debuggerd` then names
    the frames of a crash, which is the difference between a tombstone that reads and one full
    of bare offsets.
    """
    strip_tool = ndk_root() / "toolchains/llvm/prebuilt/windows-x86_64/bin/llvm-strip.exe"
    if strip_tool.is_file():
        mode = "--strip-unneeded" if release else "--strip-debug"
        run([str(strip_tool), mode, str(so)])


def assemble(
    so: Path,
    files: list[tuple[str, Path]],
    builtins: Path,
    jars: list[tuple[str, Path]],
    release: bool,
) -> Path:
    profile = "release" if release else "debug"
    work = OUTPUT / f"apk-{profile}"
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    tools = build_tools()
    base = work / "base.apk"
    link = [
        str(tools / "aapt2.exe"),
        "link",
        "-o", str(base),
        "--manifest", str(ANDROID / "AndroidManifest.xml"),
        "-I", str(platform_jar()),
        "--min-sdk-version", str(API),
        "--target-sdk-version", "35",
    ]
    if not release:
        # `run-as` then reads the game's own log and options, and a `wrap.sh` beside the library
        # sets the renderer's debug variables (`SUNRISE_FLAT_DRAWS`, ...) without a rebuild.
        link.append("--debug-mode")
    run(link)
    unsigned = work / "unsigned.apk"
    shutil.copy2(base, unsigned)
    packages = sorted(p for p in builtins.rglob("*") if p.is_file())
    presets = config_files()
    print(
        f"packing {len(files)} game files, {len(packages)} built-in mod files, "
        f"{len(jars)} jar layers and {len(presets)} preset files into {unsigned.name}"
    )
    with zipfile.ZipFile(unsigned, "a", zipfile.ZIP_STORED) as apk:
        apk.write(so, f"lib/arm64-v8a/{LIB_NAME}")
        wrap = ANDROID / "wrap.sh"
        if not release and wrap.is_file():
            # The platform runs this before the library, for a debuggable app whose libraries are
            # extracted: it exports the renderer's debug variables.
            entry = zipfile.ZipInfo("lib/arm64-v8a/wrap.sh")
            entry.create_system = 3
            entry.external_attr = 0o100755 << 16
            apk.writestr(entry, wrap.read_bytes())
        apk.writestr(ASSETS + RESOURCES_LIST, NEWLINE.join(name for name, _ in files) + NEWLINE)
        apk.writestr(
            ASSETS + MODS_LIST,
            NEWLINE.join(p.relative_to(builtins).as_posix() for p in packages) + NEWLINE,
        )
        if jars:
            apk.writestr(ASSETS + JARS_LIST, NEWLINE.join(f"{sha}.jar" for sha, _ in jars) + NEWLINE)
            for sha512, path in jars:
                apk.write(path, f"{ASSETS}jars/{sha512}.jar")
        if presets:
            apk.writestr(
                ASSETS + PRESETS_LIST,
                NEWLINE.join(name for name, _ in presets) + NEWLINE,
            )
            for name, path in presets:
                apk.write(path, f"{ASSETS}presets/{name}")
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
    final = OUTPUT / f"{profile}.apk"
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


def build_android(args: argparse.Namespace) -> None:
    src = GAME
    base = source_revision(src)
    OUTPUT.mkdir(parents=True, exist_ok=True)
    sync_mods()
    env = toolchain_env()

    resources = (args.resources or default_resources()).resolve()
    files = source_files(resources)
    version = resources_version(files)
    print(f"game files: {resources} ({len(files)} files, version {version})")

    if not args.skip_build:
        prepare_android(src, base, not args.no_reset)
        so = build_so(src, args.release, version, env)
    else:
        so = src / "target" / TARGET / ("release" if args.release else "debug") / LIB_NAME
        if not so.is_file():
            raise SystemExit(f"no {so}: build it first")

    builtins = OUTPUT / "native-mods"
    stage_builtins(src, builtins, env)
    final = assemble(so, files, builtins, jar_files(include_package_only=True), args.release)
    shutil.rmtree(builtins, ignore_errors=True)

    (OUTPUT / f"{'release' if args.release else 'debug'}-android.json").write_text(
        json.dumps(
            {
                "apk": final.name,
                "base": base,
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
    print(f"built: {final}")


def clear_scratch_cache() -> None:
    for name in SCRATCH_CACHE:
        shutil.rmtree(CACHE / name, ignore_errors=True)
    for entry in CACHE.iterdir():
        if entry.is_file() and entry.suffix == ".lock":
            entry.unlink(missing_ok=True)


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Build the Sunrise modpack: the PC game, or the Android package.",
    )
    parser.add_argument(
        "--android",
        action="store_true",
        help="build the Android package (.output/release.apk, .output/debug.apk)",
    )
    parser.add_argument(
        "--release",
        action="store_true",
        help="build the optimized release profile (desktop-release, or release.apk)",
    )
    parser.add_argument("--no-reset", action="store_true", help="reuse the source tree as it is")
    parser.add_argument(
        "--skip-build",
        action="store_true",
        help="(Android) reuse the built .so and only repack the APK",
    )
    parser.add_argument(
        "--resources",
        type=Path,
        help="(Android) the prepared game files to ship",
    )
    parser.add_argument(
        "--low",
        action="store_true",
        help="build at below-normal priority with half the cores, so other programs stay responsive",
    )
    args = parser.parse_args()
    if args.low:
        use_low()
    OUTPUT.mkdir(parents=True, exist_ok=True)
    try:
        if args.android:
            build_android(args)
        else:
            build_desktop(args)
    finally:
        clear_scratch_cache()


if __name__ == "__main__":
    main()
