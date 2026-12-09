# Sunrise modpack build

This is a single-source-tree modpack build. `.src/` is reset and rebuilt by the
script; mod sources live in `mods/`, a checkout of the pack's own repository, and
in `pack/cache/mods`, where the repositories its `mods.def` lists are fetched at
build time (see "Where mods come from"); build inputs and outputs live in
`pack/` and `.output/`.

## Layout

```text
.src/                 game source, reset to the commit checked out there on every build
mods/                 the pack's mod sources: its own git repository, cloned here
mods/mods.def        repositories fetched into pack/cache/mods at build time
mods/<id>             a mod built into both targets
mods/_android/<id>    a mod built into the Android package only
pack/build.py         the one build driver: PC game and Android package
pack/android/         the Android package: manifest, patched crates, crate sources
pack/tools/           pinned horizon-mixins tool
pack/config/          presets shipped with the build (see "Preset config")
pack/cache/           Modrinth jars and the mod repositories; every other cache is scratch
.output/              every build output (see "Build")
```

## Build

```sh
./update.sh             # src checkout (see Scripts)
git clone <mods repository> mods   # first time only

python pack/build.py                      # PC game, debug    -> .output/desktop-debug/
python pack/build.py --release            # PC game, release  -> .output/desktop-release/
python pack/build.py --android            # Android, debug    -> .output/debug.apk
python pack/build.py --android --release  # Android, release  -> .output/release.apk
python pack/build.py --android --low      # the same, kept out of the way of other programs
```

`--low` runs every step the build starts at below-normal process priority and
caps cargo at half the cores, so a build leaves the machine usable; it costs
build time and nothing else.

`build.py`:

1. Reads the upstream commit from `.src/` (`git rev-parse HEAD`) and runs
   `git reset --hard <commit>` and `git clean -fd` there (not `-fdx`, so
   `target/` and caches stay). Update the upstream version in `.src/` with git;
   there is no separate base pin.
2. Clones or updates every repository `mods/mods.def` links, shallow
   (`--depth=1`) into `pack/cache/repos/` — a commit in the URL pins that
   revision, otherwise the tip of the URL's branch (or the default branch) is
   used — copies the single mod each repository holds into
   `pack/cache/mods/<path>`, then discovers every `sunrise-mod.toml` below
   `mods/` and that cache and copies each mod into `.src/extras/mods/<id>/`.
   Lines that disappeared remove their clones on the next build.
3. Generates builtin manifests/Cargo entries and appends the mod entry point.
4. Converts each mod's existing `[[native.mixin]]` rows to a horizon-mixins
   input. Mods' `[native].sunrise` pins are ignored: reset, mixin and build all
   use the `.src/` commit, and a mixin that does not apply fails the build
   instead of being skipped.
5. Runs `horizon-mixins apply` on a tiny generated workspace that contains only
   the target functions, then copies the patched functions and generated
   support modules back into `.src/`.
6. Builds `sunrise-official` and stages builtin resources.
7. Copies the result into `.output/desktop-debug/` (or `desktop-release/` with
   `--release`) and seeds `pack/config/` beside the exe.

No full game source copy is made at any point.

`pack/cache` keeps three kinds of state. `pack/cache/jars` is downloaded from
Modrinth and survives between builds: a jar fetched once is not fetched again.
`pack/cache/repos` holds the shallow clones of the repositories `mods/mods.def`
links, `pack/cache/mods` the one mod copied out of each; both are updated on
every build and kept between builds (only commits the cache lacks are fetched). `pack/cache/mixins`, `mixin-applied` and
`mixin-workspace` are generated from the mods and the source on every build, so
they are deleted once the build ends.

## Android package

`pack/android/docs.md` is the longer note: what the package is, why the resources ship inside
it, the native-TLS target, the touch mod's mixin, and how to debug on a device. `pack/android/solved.md` keeps the bugs that are fixed, and why they happened.

```sh
python pack/build.py --android --release    # .output/release.apk
```

The same steps as the PC build (reset, mods, mixins), then `pack/android/android.patch` is
applied, `pack/android/crate/` lands in `.src/crates/sunrise-android`, and the game is
built for `aarch64-linux-android` as a NativeActivity `cdylib`: no Gradle, no Java, no
`classes.dex` (`android.app.NativeActivity` with `android.app.lib_name = sunrise_android`).
`aapt2 link`, the `.so` and the assets, `zipalign`, `apksigner` with
`pack/android/debug.keystore` (created on the first build) make the APK.

Android starts the game with no command line, so the prepared game files are shipped in
the APK's assets and unpacked on the first start into the app's private folder, below
`.local/sunrise-client/<version>` — the relative path `launch_options.rs` looks in when
no `--resources` is given — with the built-in mods' packages in `sunrise-native-mods/`.
`--android` strips the `.so` with the NDK's `llvm-strip` before packing it.

A mod directory named `_android` (anywhere below `mods/`, with everything in it)
belongs to the Android package only: the PC build skips it and `--android` builds
it in. No other suffix means anything, `-android` included, and a mod may sit at
any depth below `mods/`. `touch` and `account_changer` are the two today —
the phone's controls and its offline-name switcher.

The mod's own settings screen (the Mods screen's Config button) holds the long-press threshold
as a native slider setting and one button that opens the placement page, where its buttons are
added, moved, bound to a key, resized, faded and hidden; they are saved to
`config/touch_android.txt`. The thumb stick, the hotbar taps and the tap/long-press click
behaviour are fixed. Android's back button is turned into Escape by `android.patch`, so it
closes whatever screen is open.

The game is built against `pack/android/aarch64-linux-android.json`, the built-in target with
native TLS turned on, with `rust-src` installed and `-Z build-std=std` (a first build takes
longer; everything, std included, is compiled for the target). Rust's Android targets give every
`thread_local!` one of bionic's 128 `pthread_key_create` slots, and a game this size runs out
when the server side starts, aborting with `fatal runtime error: out of TLS keys`. The file is
named after the built-in target on purpose: crates with
`[target.aarch64-linux-android.dependencies]` keep resolving. Native TLS lowers to emutls here,
so the NDK's compiler-rt archive is linked in (`-C link-arg`), which `--android` finds in the
NDK.

`--resources` selects the prepared files (default: the newest `sunrise-resources.json` under
`.output/*/.minerust/.local/sunrise-client/`, `.game/.minerust/...`, or an older
`pack/.output/`, `pack/output/`, `.release/`); `--skip-build` repacks the APK around an
existing `.so`; `--no-reset` keeps the source tree as it is.

## Preset config

`pack/config/` holds files that are laid out in the game's folder as they are:
its tree is copied to the output directory beside `sunrise-official.exe`, and on
Android the same tree ships in the APK and is written into `files/` on start.
Only files that are not there yet are written, so a player's own settings, worlds
and logs stay; a changed preset reaches a device that already has the file only
after deleting it (or clearing the app's data).

`pack/config/sunrise-graphics.txt` is the graphics preset the pack ships: the
game's full settings file with GPU culling on (`gpuCullingMode`, plus `gpuCulling`
and `gpuCullingWritten` kept equal to it, which is how the game tells a preset
from later choice). Add `options.txt`, `config/...`, resource pack folders and
whatever else the game reads to this tree the same way.

## Scripts

```sh
./update.sh              # fetch the latest official commit into .src/ (depth=1)
./build.sh               # PC debug build   -> .output/desktop-debug/
./build.sh --release     # PC release build -> .output/desktop-release/
./build.sh --android     # Android APK      -> .output/{debug,release}.apk
```

## Where mods come from

`mods/` is not committed here: it is the pack's own repository, cloned into
`mods/` because `pack/build.py` scans whatever is there.

```sh
git clone <mods repository> mods
```

A build collects mods from two places, both scanned for `sunrise-mod.toml` at
any depth:

- `mods/` itself, the repository's own mods: `mods/<id>/` is built into both
  targets, `mods/_android/<id>/` into the Android package only. A directory is
  Android-only exactly when it is named `_android`; nothing matches on names
  like `-android`, and the rest of the subdirectory scan is unchanged.
- `pack/cache/mods/`, where the links of `mods/mods.def` are cloned at build
  time (shallow, `--depth=1`; the clone itself sits in `pack/cache/repos/`):

  ```text
  # one link per line, blank lines and lines starting with # are ignored
  # a commit in the URL pins that revision
  https://github.com/arismoko/horizon-rust-mods/tree/76e10db34981cfda7cdde8eb2c67ae6fbde62645
  # no commit means the default branch's latest
  https://github.com/OlaHulleberg/create-sunrise
  # a branch or commit plus a folder: /tree/<ref>/<dir>
  https://github.com/arismoko/sunrise-ports/tree/sunrise/armorhud
  ```

  One link is one mod: the scope the link names (the repository root, or the
  folder after `/tree/<ref>`) must hold exactly one `sunrise-mod.toml`; a scope
  with zero or several of them fails the build. Only that mod's folder is copied
  below `pack/cache/mods/<path>`, where `path` is the folder in the tree URL (or
  the repository name when the URL names no folder); a path with an `_android`
  folder keeps the mod out of the PC build. Every link to the same repository
  shares one shallow clone. A build reads the tips with `git ls-remote` and
  `fetch`es only the commits the cache lacks, so a repeat build downloads
  nothing; a line that is removed drops its clone and its mod on the next build.

With an empty `mods/` the build still works, it just has no mods. Each mod's own
licence applies to its sources.

## Mod compatibility

Mod source is responsible for matching the checked-out game source: target
paths, API signatures and native support modules live in `mods/<id>/`, not in
the build tool. If a mod cannot be applied against the current source, the
build fails; there are no per-mod retargeting or stub fallbacks.

## Adding a mod

- Put the mod in `mods/<id>/`, or in `mods/_android/<id>/` for an Android-only one;
  there is no list to update for your own mods, nothing to register.
- A mod from its own repository goes into `mods/mods.def`: one line per
  repository, a plain URL or a GitHub tree URL (`/tree/<branch-or-commit>/<dir>`),
  no other syntax. One line, one repository, and exactly one
  `sunrise-mod.toml` in it, because one line builds one mod.
- Builtin-only mods need only a `sunrise-mod.toml` and `Cargo.toml`.
- Mods with mixins also need their targets written against the checked-out
  source. Add any new mixin target module to `TARGET_FILES` in `pack/build.py`.
