# Sunrise modpack build

This is a single-source-tree modpack build. `.src/` is reset and rebuilt by the
script; mod sources live in `mods/`; build inputs and outputs live in `pack/`.

## Layout

```text
.src/                 game source, reset to the commit checked out there on every build
mods/<id>             every mod source; all are discovered automatically
pack/profile.toml     game source and mixin tool settings
pack/build.py         build driver
pack/build-android.py Android package driver
pack/android/         the Android package: manifest, patched crates, crate sources
pack/fetch.py         optional pinned source fetcher
pack/tools/           pinned horizon-mixins tool
pack/cache/           generated mixin inputs and minimal mixin workspace
pack/output/          debug build output
.release/             optimized release build output
```

## Build

```sh
python pack/fetch.py   # optional; only fetches mods with a url
python pack/build.py

# Optimized, publishable build (release profile), written to .release/
python pack/build.py --release
```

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
7. Copies the result into `pack/output/` (or `.release/` with `--release`).

No full game source copy is made at any point.

## Android package

```sh
python pack/build-android.py --release      # pack/output/android/*.apk
```

The same steps as `build.py` (reset, mods, mixins), then `pack/android/android.patch` is
applied, `pack/android/crate/` lands in `.src/crates/sunrise-android`, and the game is
built for `aarch64-linux-android` as a NativeActivity `cdylib`: no Gradle, no Java, no
`classes.dex` (`android.app.NativeActivity` with `android.app.lib_name = sunrise_android`).
`aapt2 link`, the `.so` and the assets, `zipalign`, `apksigner` with
`pack/android/debug.keystore` (created on the first build) make the APK.

Android starts the game with no command line, so the prepared game files are shipped in
the APK's assets and unpacked on the first start into the app's private folder, below
`.local/sunrise-client/<version>` — the relative path `launch_options.rs` looks in when
no `--resources` is given — with the built-in mods' packages in `sunrise-native-mods/`.
`build-android.py` strips the `.so` with the NDK's `llvm-strip` before packing it.

`--resources` selects the prepared files (default: the newest
`.release/.minerust/.local/sunrise-client/*`); `--skip-build` repacks the APK around an
existing `.so`; `--no-reset` keeps the source tree as it is.

## Scripts

```sh
./update.sh          # fetch the latest official commit into .src/ (depth=1)
./build-dev.sh       # debug build into pack/output/
./build-release.sh   # optimized release build into .release/
```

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
