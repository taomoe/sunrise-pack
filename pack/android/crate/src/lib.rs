//! The Android build of the game: a NativeActivity `cdylib` around `sunrise-official`.
//!
//! Android starts the game with no command line, so nothing can name `--resources`: the
//! prepared game files ship in the APK's assets, and the first start unpacks them into the
//! app's private folder, below the relative path the game looks in when no `--resources`
//! is given (`game/runtime/launch_options.rs`). The built-in mods' packages ship the same
//! way, beside the game folder (`sunrise-native-mods/`).
#![allow(unsafe_code)]

use android_activity::AndroidApp;
use std::path::{Path, PathBuf};

/// Stamped by `pack/build-android.py` from the shipped game files' names and sizes.
const VERSION: &str = match option_env!("SUNRISE_ANDROID_RESOURCES") {
    Some(version) => version,
    None => "development",
};
/// The folder the game looks in for its prepared files: `.local/sunrise-client/<version>`.
const GAME_FILES: &str = "sunrise-client";
const GAME_VERSION: &str = "26.3";

#[unsafe(no_mangle)]
pub fn android_main(app: AndroidApp) {
    android_logger::init_once(
        android_logger::Config::default()
            .with_max_level(log::LevelFilter::Info)
            .with_tag("sunrise"),
    );
    log::info!("android_main: starting");
    let Some(data) = app.internal_data_path() else {
        log::error!("the app has no internal data folder");
        return;
    };
    let home = data.join("home");
    if let Err(error) = std::fs::create_dir_all(&home) {
        log::error!("creating {}: {error}", home.display());
        return;
    }
    unsafe {
        std::env::set_var("SUNRISE_HOME", &home);
    }
    if let Err(error) = std::env::set_current_dir(&data) {
        log::error!("entering {}: {error}", data.display());
        return;
    }
    log::info!("the game folder is {}", data.display());

    if let Err(error) = unpack_all(&app, &data) {
        log::error!("unpacking the game files: {error}");
        return;
    }
    if let Err(error) = seed_presets(app.asset_manager(), &data) {
        log::warn!("seeding the pack's presets: {error}");
    }

    sunrise_core::android::set_app(app.clone());
    sunrise_official::register();
    log::info!("starting the game");
    sunrise_game::main_with(sunrise_official::BUILTINS);
    log::info!("the game returned: exiting");
    std::process::exit(0);
}

/// The pack's presets (`pack/config`), laid out in the game folder on every start: only the
/// files that are not there yet, so a player's own settings, worlds and logs stay.
fn seed_presets(assets: ndk::asset::AssetManager, data: &Path) -> std::io::Result<()> {
    let Some(list) = open_asset(&assets, "presets.list") else {
        return Ok(());
    };
    let mut list = std::io::BufReader::new(list);
    let mut line = String::new();
    let mut seeded = Vec::new();
    loop {
        line.clear();
        if std::io::BufRead::read_line(&mut list, &mut line)? == 0 {
            break;
        }
        let name = line.trim();
        if name.is_empty() {
            continue;
        }
        let path = data.join(name);
        if path.exists() {
            continue;
        }
        let Some(mut asset) = open_asset(&assets, &format!("presets/{name}")) else {
            log::warn!("the preset {name} is missing from the assets");
            continue;
        };
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent)?;
        }
        let mut file = std::fs::File::create(&path)?;
        std::io::copy(&mut asset, &mut file)?;
        seeded.push(name.to_owned());
    }
    if !seeded.is_empty() {
        log::info!("seeded {} preset file(s): {}", seeded.len(), seeded.join(", "));
    }
    Ok(())
}

fn game_files(data: &Path) -> PathBuf {
    data.join(".local")
        .join(GAME_FILES)
        .join(GAME_VERSION)
}

/// The shipped files change with every build: one stamp covers both trees. The game files
/// carry the build's version, the built-in mods the hash of their whole tree: a rebuilt mod
/// unpacks again even when the prepared game files did not change and the set kept its file
/// names.
fn unpack_all(app: &AndroidApp, data: &Path) -> std::io::Result<()> {
    let stamp = data.join(".sunrise-android");
    let assets = app.asset_manager();
    let game = game_files(data);
    let stamp_for = format!("{VERSION}-{:016x}", hash(&stamp_bytes(&assets)?));
    if std::fs::read_to_string(&stamp).ok().as_deref() == Some(stamp_for.as_str())
        && game.join("sunrise-resources.json").is_file()
        && data.join("sunrise-native-mods").is_dir()
        && open_asset(&assets, "jars.list").is_none_or(|_| data.join("home/jars").is_dir())
    {
        log::info!("the game files are already unpacked");
        return Ok(());
    }
    log::info!("unpacking the built-in mods into {}", data.display());
    std::fs::remove_dir_all(data.join("sunrise-native-mods")).ok();
    unpack(&assets, "native-mods.list", data)?;
    if open_asset(&assets, "jars.list").is_some() {
        let jars = data.join("home/jars");
        log::info!("unpacking the jar layers into {}", jars.display());
        std::fs::remove_dir_all(&jars).ok();
        unpack(&assets, "jars.list", &jars)?;
    }
    log::info!("unpacking the game files into {}", game.display());
    unpack(&assets, "resources.list", &game)?;
    // The packed file names the machine that prepared it, so this folder packs its own.
    let packed = game.join(sunrise_core::prepared_files::FILE_NAME);
    let _ = std::fs::remove_file(&packed);
    match sunrise_core::prepared_files::write(&game) {
        Ok(()) => log::info!("packed {}", packed.display()),
        Err(error) => log::warn!("packing {}: {error}", packed.display()),
    }
    std::fs::write(&stamp, stamp_for)?;
    Ok(())
}

/// FNV-1a of the bytes an unpack stamp is taken over.
fn hash(bytes: &[u8]) -> u64 {
    let mut hash = 0xcbf2_9ce4_8422_2325u64;
    for byte in bytes {
        hash ^= u64::from(*byte);
        hash = hash.wrapping_mul(0x100_0000_01b3);
    }
    hash
}

/// What the unpack stamp is taken over: the mod list, the jars it names, then every file the
/// mod list names.
///
/// The names alone cannot notice a rebuilt mod: it keeps its file names and only its
/// version moves, and the packages left by an earlier start then refuse to load
/// (`Compiled native mods cannot be loaded`). The mod tree is small, so all of it is hashed.
fn stamp_bytes(assets: &ndk::asset::AssetManager) -> std::io::Result<Vec<u8>> {
    let list = read_list(assets, "native-mods.list")?;
    let mut bytes = list.clone();
    if let Some(mut jars) = open_asset(assets, "jars.list") {
        bytes.push(0);
        std::io::Read::read_to_end(&mut jars, &mut bytes)?;
    }
    for name in String::from_utf8_lossy(&list).lines() {
        let name = name.trim();
        if name.is_empty() {
            continue;
        }
        let mut asset = open_asset(assets, &format!("native-mods/{name}"))
            .ok_or_else(|| std::io::Error::other(format!("assets/native-mods/{name} is missing")))?;
        bytes.push(0);
        std::io::Read::read_to_end(&mut asset, &mut bytes)?;
    }
    Ok(bytes)
}

/// One `list` asset, whole.
fn read_list(assets: &ndk::asset::AssetManager, list: &str) -> std::io::Result<Vec<u8>> {
    let mut asset = open_asset(assets, list)
        .ok_or_else(|| std::io::Error::other(format!("no {list} in the assets")))?;
    let mut bytes = Vec::new();
    std::io::Read::read_to_end(&mut asset, &mut bytes)?;
    Ok(bytes)
}

/// Copy the assets one `list` names, `/`-separated and relative to `into`.
fn unpack(
    assets: &ndk::asset::AssetManager,
    list: &str,
    into: &Path,
) -> std::io::Result<()> {
    let folder = list.trim_end_matches(".list");
    let names = open_asset(assets, list)
        .ok_or_else(|| std::io::Error::other(format!("no {list} in the assets")))?;
    let mut names = std::io::BufReader::new(names);
    let mut line = String::new();
    let mut files = 0usize;
    let mut bytes = 0u64;
    loop {
        line.clear();
        if std::io::BufRead::read_line(&mut names, &mut line)? == 0 {
            break;
        }
        let name = line.trim();
        if name.is_empty() {
            continue;
        }
        let path = into.join(name);
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent)?;
        }
        let mut asset = open_asset(assets, &format!("{folder}/{name}"))
            .ok_or_else(|| std::io::Error::other(format!("assets/{folder}/{name} is missing")))?;
        let mut file = std::fs::File::create(&path)?;
        bytes += std::io::copy(&mut asset, &mut file)?;
        files += 1;
    }
    log::info!("unpacked {files} files, {bytes} bytes");
    Ok(())
}

/// An APK asset by its `/`-separated name.
fn open_asset(assets: &ndk::asset::AssetManager, name: &str) -> Option<ndk::asset::Asset> {
    let name = std::ffi::CString::new(name).ok()?;
    assets.open(&name)
}
