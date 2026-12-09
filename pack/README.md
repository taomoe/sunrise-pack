# Sunrise modpack build

This is a single-source-tree modpack build. `.src/` is reset and rebuilt by the
script; mod sources live in `mods/` (NOT part of this repository, see "Where mods
come from"); build inputs and outputs live in `pack/`.

## Layout

```text
.src/                 game source, reset to the commit checked out there on every build
mods/<id>             every mod source, git-ignored and supplied locally
pack/profile.toml     game source and mixin tool settings
pack/build.py         the one build driver: PC game and Android package
pack/android/         the Android package: manifest, patched crates, crate sources
pack/fetch.py         optional pinned source fetcher
pack/tools/           pinned horizon-mixins tool
pack/config/          presets shipped with the build (see "Preset config")
pack/cache/           the Modrinth jar download cache; every other cache is scratch
.output/              every build output (see "Build")
```

## Build

```sh
python pack/fetch.py   # optional; only fetches mods with a url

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
   `target/` and caches stay). Update the upstream version with git, not with
   the profile; there is no separate base pin.
2. Discovers every `mods/<id>/sunrise-mod.toml` and copies it into
   `.src/extras/mods/<id>/`.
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

`pack/cache` keeps two kinds of state. `pack/cache/jars` is downloaded from
Modrinth and survives between builds: a jar fetched once is not fetched again.
`pack/cache/mixins`, `mixin-applied` and `mixin-workspace` are generated from the
mods and the source on every build, so they are deleted once the build ends.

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

A mod whose folder ends in `-android` or `_android` belongs to the Android package only:
the PC build skips it (`touch_android` is the one today) and `--android` builds it in. `touch-android` is the
phone's controls — the thumb stick, the look drag and the action buttons — as a client mod
whose one mixin takes `WindowEvent::Touch` where the game ignores it
(`src/mixins/window_event.rs`, applied to `runtime/window_handler`'s `window_event`).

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
python pack/fetch.py     # optional: fetch mods that live in their own repository
./build.sh               # PC debug build   -> .output/desktop-debug/
./build.sh --release     # PC release build -> .output/desktop-release/
./build.sh --android     # Android APK      -> .output/{debug,release}.apk
```

## Where mods come from

`mods/` is not committed: the directory is in `.gitignore`. A build reads whatever
is there, so put the mod sources in `mods/<id>/` yourself, or let `pack/fetch.py`
clone the ones pinned in `pack/profile.toml`:

```toml
[[mods]]
id = "create-sunrise"
source = "mods/create-sunrise"
url = "https://github.com/OlaHulleberg/create-sunrise"
commit = "74097ee21a23a5cff64e304df43f05a45d2ccbb7"
```

A mod that keeps its own repository is fetched this way; mods without a `url` are
treated as local sources and left alone. With an empty `mods/` the build still
works, it just has no mods. Each mod's own licence applies to its sources.

## Mod compatibility

Mod source is responsible for matching the checked-out game source: target
paths, API signatures and native support modules live in `mods/<id>/`, not in
the build tool. If a mod cannot be applied against the current source, the
build fails; there are no per-mod retargeting or stub fallbacks.

## Adding a mod

- Put the mod in `mods/<id>/`; no profile row is needed.
- Builtin-only mods need only a `sunrise-mod.toml` and `Cargo.toml`.
- Mods with mixins also need their targets written against the checked-out
  source. Add any new mixin target module to `TARGET_FILES` in `pack/build.py`.
