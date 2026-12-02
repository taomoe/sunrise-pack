# Android 包开发笔记

给以后改这个 APK 的人（或 agent）看的：现状、为什么这么写、踩过的坑、怎么迭代。

目录：`pack/android/` 放打包所需的全部输入，驱动脚本是 `pack/build.py --android`（PC 与安卓同一个脚本）。
已经修好的问题（连同当时的弯路）记在 [solved.md](solved.md)。

---

## 1. 现在的形态

| 项 | 值 |
| --- | --- |
| 包名 | `io.github.sunrise.minerust` |
| Activity | `android.app.NativeActivity`（`android.app.lib_name = sunrise_android`） |
| Java 代码 | 无（`hasCode=false`），无 Gradle，无 dex |
| 原生库 | `lib/arm64-v8a/libsunrise_android.so`（cdylib，`crates/sunrise-android`） |
| minSdk / targetSdk | 26 / 35 |
| 屏幕 | `landscape`，`configChanges` 里**不能**写 `mcc`/`mnc`/`display`（aapt2 直接报错） |
| 产物 | `pack/.output/release.apk` / `pack/.output/debug.apk`（约 700–880 MB） |

打 APK 的三步就是 `aapt2 link` → 用 python `zipfile`（`ZIP_STORED`）塞 `.so` 和 assets → `zipalign -f -p 4` → `apksigner`（`pack/android/debug.keystore`，首次构建自动生成）。没有 `zip` 命令可用，别用批处理拼 zip。

## 2. 构建命令

```sh
python pack/build.py --android             # debug（默认）-> pack/.output/debug.apk
python pack/build.py --android --release   # 出包用     -> pack/.output/release.apk
python pack/build.py --android --release --skip-build --no-reset   # 只重新打包，复用已有 .so
```

- `--skip-build` 只重打包（约 3–5 分钟，主要是 751 MB 的 zip 和签名）。
- `--no-reset` **不能**和重新应用 mixin 一起用：`.src` 已经被 mixin 改过，再 apply 会报 `E_RESERVED_NAME`/`E_TARGET_NOT_FOUND`。也就是说 `--skip-build` 才是安全的复用姿势，`--no-reset` 只在"完全不动源码"时有意义。
- 需要环境：NDK（自动在 `C:/Android/android-sdk/ndk/*` 里找最新）、SDK build-tools、JDK（`apksigner`/`keytool`）、`rustup component add rust-src`（`-Z build-std` 要它）。
- 网络代理：脚本不设，`cc`/cargo 如果需要下载 crate 自己带 `HTTP_PROXY=http://127.0.0.1:7890`。

### 编译时间（实测，i5-13490F，release）

| 场景 | 时间 |
| --- | --- |
| 全量（含 std 的 `-Z build-std`、所有 crate + 链接） | ≈ 20 分钟 |
| 只改 gameplay 侧一个文件（下游全重编 + LTO 链接） | 12–18 分钟 |
| 只改 `crates/sunrise-android`（重链一次 cdylib） | ≈ 11.5 分钟 |

也就是说**大头是链接和 LTO**：`[profile.release] lto = "thin"` + `codegen-units = 1`。debug 没量过，但这两个开关关掉后编译和链接都会明显变快，不是"差不多"。所以脚本默认 debug；只有出包时才 `--release`。debug 的 `.so` 更大，但 `--android` 统一 strip（release `--strip-unneeded`，debug `--strip-debug` 留符号表给 tombstone）。

磁盘：`.src/target` 约 6 GB（release + std），APK 751 MB，`pack/.output/native-mods` 里还有一份 staged 的 native-mods（打完就删）。C 盘很紧时删 `.src/target/debug` 和 `target/aarch64-linux-android/debug`。

## 3. 资源为什么在包里、怎么进去

手机上 `--resources` 无从传起：`launch_options.rs` 在没有该参数时看的是**相对路径** `.local/sunrise-client/26.3`。于是：

1. PC 上 `sunrise-prepare` 出来的东西（`.release/.minerust/.local/sunrise-client/26.3`，约 28k 文件 / 600 MB，含 `.ogg`）原样进 APK 的 assets：
   - `assets/resources/<相对路径>`（`ZIP_STORED`，别再压一遍）
   - `assets/resources.list`（换行分隔的文件名清单）
   - `assets/native-mods/<包内相对路径>` + `assets/native-mods.list`
2. 首次启动 `sunrise_android::unpack_all`：解到 `internal_data_path()`（= `/data/user/0/<pkg>/files`）下，然后把进程 cwd 设成它，`SUNRISE_HOME` 设成 `files/home`，于是默认资源查找直接命中，**游戏侧不用改一行**。
3. 解完删掉 prepared 的 `sunrise-data.bin` 并用 `sunrise_core::prepared_files::write` 在设备上重打一份（`sunrise-data.bin` 头部记录了 prepare 时的绝对路径，PC 那份在手机上会被静默忽略，回退成两万多次 open）。

### 解包版本戳

`files/.sunrise-android` 的内容 = `"{资源版本}-{mods 内容的 FNV64}"`，两者都变才不重新解包：

- 资源版本由 `--android` 按「文件名 + 大小」算 sha256 前 16 位，编译期通过 `SUNRISE_ANDROID_RESOURCES` 塞进 `.so`；
- mods 那份用运行时哈希，**因为改 mod 不一定会改资源**（曾经因此漏解包，启动时报某个 native mod 的目录不存在）；哈希覆盖 `native-mods.list` **和它列的每个文件的字节**（一共 2 MB 出头，开机读一遍无所谓）。只哈希文件名不够：改了 mod 内容/版本号而文件集合没变时戳不变，旧包留在设备上，运行时会报已编译 mod 的版本不匹配，随后在 jni 的释放路径上二次 panic 直接 abort——重装 APK 也救不回来，只能 `pm clear`。

解包一次约 8–20 秒（600 MB），只在版本变化时发生。

### 预设（`pack/config`）

`pack/config/**` 原样进 APK：`assets/presets.list` + `assets/presets/<相对路径>`，`seed_presets` 在每次启动时把它们写到 `files/` 下（也就是游戏的 cwd），**只写还不存在的文件**，玩家自己的设置、存档、日志都不动。因此改预设后想让设备生效，得先删掉对应文件（或 `pm clear`）。桌面端同理由 `pack/build.py` 的 `seed_config` 做到 exe 旁边。

目前只有 `pack/config/sunrise-graphics.txt`（GPU culling 打开：`gpuCullingMode:true`，`gpuCulling`/`gpuCullingWritten` 与它保持一致——这是游戏区分"预设值"和"后来改过"的方式）。

## 4. `pack/android/android.patch`：对 `.src` 的 20 处改动

`build.py` 的对齐原则：`.src` 是一次性的，所有修改以补丁形式保存，每次构建 reset 后 `git apply`，打不上就构建失败（和 mixin 同哲学）。追加新改动时请**重新生成整个 patch**，不要手改。

| 改动 | 原因 |
| --- | --- |
| `crates/sunrise-core/src/android.rs` + 三处 `EventLoop::new()` → `new_loop()` | 安卓的 EventLoop 必须 `with_android_app(app)`；`AndroidApp` 由 `android_main` 存进 `sunrise-core`。EventLoop 必须在 `android_main` 线程上创建 |
| `sunrise-client-render` 的 `suspend_surface`/`resume_surface`，`window_handler`/`loading_screen` 的 `suspended` 与 `resumed` | 切后台再回来会黑屏：`Suspended` 时必须丢掉 surface，`Resumed` 时在新 native window 上重建（复盘见 [solved.md](solved.md)） |
| `sunrise-client-input`：arboard 移出 android 依赖 + 剪贴板 shim | arboard 没有安卓后端 |
| `keybinds`/`window_handler`：`key_without_modifiers`、`platform_key_code` | 安卓 winit 不提供那两个扩展 trait |
| `game/interface/key_codes.rs`：`NamedKey::BrowserBack` → `KeyCode::Escape`（仅 android） | 返回键/返回手势等于按一次 ESC：关界面、退菜单 |
| `sunrise-dualsense`：`cfg(ios)` 扩到 `any(ios, android)` | hidapi 无安卓后端，走"无输出"路径 |
| `sunrise-mod-package`：`holder`/`local_control` 放开 android，`runtime.rs` 的 `sunrise-native-mods` 查找回退到 cwd | 安卓 `current_exe()` 是 `/system/bin/app_process64`，包不能放它旁边；游戏目录才是 `files/` |
| `Cargo.toml` 加 `crates/sunrise-android` 成员 | 入口 crate |

顺序很重要：`--android` 先 `git apply` 这个补丁、再跑 mod mixin。mixin 工具写回的
目标文件是 LF 行尾，而 `.src` 检出在 `core.autocrlf=true` 下是 CRLF，先 mixin 的话
`git apply` 会以「patch does not apply」拒绝 `window_handler.rs`（两个都要改它）。
mixin 工具从打完补丁的源码拷贝目标文件，所以补丁里的函数照样在。

`crates/sunrise-android`（源码在 `pack/android/crate/`，构建时拷进 `.src`）只做四件事：`android_logger` 初始化、准备/解包目录、`sunrise_core::android::set_app`、`sunrise_official::register()` + `sunrise_game::main_with(sunrise_official::BUILTINS)`。

### 三条硬约束

1. 永远带资源启动（没资源会走 `no_resources` 的另一条 EventLoop）。
2. 不传 `--control/--frames/--world-frames/--benchmark/--headless`（会走 `synchronous_startup` 的另一条 EventLoop）。
3. 退出用 `std::process::exit(0)`。

## 5. `out of TLS keys`：这个端口最关键的一个坑

**症状**：进标题画面没问题，一点「Create New World」进程立刻 SIGABRT，崩在 `Server thread`，logcat 里只有一行：

```
fatal runtime error: out of TLS keys, aborting
```

**原因**：Rust 官方 Android target 的 `target_thread_local` 是关的，std 走 `sys/thread_local/os.rs`，**每个 `thread_local!` 变量都要一个 `pthread_key_create` 槽位**；bionic 的上限是 128。这游戏的 TLS 变量数量超过 128，标题画面还够用，服务端一起来就爆。

**验证方法**（不依赖游戏）：一个只有 `android-activity` 的最小 cdylib，用宏生成 140 个带 `Drop` 的 `thread_local!` 并逐个 touch，就能复现；x86_64 原生跑也一样，所以**不是 MuMu 的 arm64 翻译层（houdini）的问题**，真机同样会炸。

**解法**（已进脚本）：

1. `pack/android/aarch64-linux-android.json` = `rustc --print target-spec-json` 导出的官方 spec，只改 `"has-thread-local": true`。std 于是用 `sys/thread_local/native`，TLS 走 `#[thread_local]`，数量不限。
2. 该 target 下 `#[thread_local]` 在 LLVM 里降到 **emutls**，需要 `__emutls_get_address`：链接 NDK 的 `toolchains/llvm/prebuilt/windows-x86_64/lib/clang/*/lib/linux/libclang_rt.builtins-aarch64-android.a`（`-C link-arg=<绝对路径>`，**必须是 Windows 路径**，MSYS 的 `/c/...` 传进去 clang 说找不到文件）。
3. std 要自己编：`RUSTC_BOOTSTRAP=1` + `-Z json-target-spec -Z build-std=std`，所以需要 `rust-src` 组件。
4. **JSON 的文件名必须还是 `aarch64-linux-android`**：cargo 用 target 名匹配依赖，`cpufeatures` 之类写着 `[target.aarch64-linux-android.dependencies] libc`，换个名字（`...-tls`）就解析不到，直接 `unresolved import libc`。

相关环境变量都由 `toolchain_env()` 一起给出：`CC_aarch64_linux_android`、`AR_...`、`RANLIB_...`、`CARGO_TARGET_AARCH64_LINUX_ANDROID_LINKER`、`CARGO_TARGET_AARCH64_LINUX_ANDROID_RUSTFLAGS`。

> 顺带记住：改这两个开关（target spec / build-std）会让**所有 crate 包括 std 重编**，别在改 UI 的循环里动它们。

## 6. 调试与试玩

```sh
adb devices -l                       # 现在常有两个设备：模拟器 + 真机，所有命令都要 -s
adb -s <serial> install -r pack/.output/release.apk
adb -s <serial> logcat -c; adb -s <serial> shell am start -n io.github.sunrise.minerust/android.app.NativeActivity
adb -s <serial> logcat -d | grep -E "sunrise *:|RustStdoutStderr"
```

- 关键日志：`sunrise_android: unpacked N files`、`starting the game`、`content from N mod(s)`、`renderer: device ready`、`first frame`。崩了看 `RustStdoutStderr`（panic 文本在那里）和 `F DEBUG`（tombstone）。
- 截图：`adb shell screencap -p /data/local/tmp/x.png && adb pull /data/local/tmp/x.png`（MSYS 下 `adb pull /sdcard/...` 会被路径转换吃掉，加 `MSYS2_ARG_CONV_EXCL='*'` 或用 `/data/local/tmp`）。
- 模拟点击：`adb shell input tap X Y`、`input swipe X1 Y1 X2 Y2 时长`，坐标就是**横屏帧缓冲**坐标（和截图一致）。
- 模拟器 `emulator-5554`（MuMu，x86_64 + houdini 跑 arm64）能用，实测 Vulkan 走宿主 GPU（Adreno 640 字符串），24–39 FPS；真机型号 `houji`（arm64-v8a, SDK 36）。
- `.tmp/android-smoke` 里留着最小 `android-activity` 冒烟工程（**不在 git 里**，`.tmp` 被忽略）：验证 winit 事件、TLS 数量、资源解包这类平台问题时非常快（编译 15 秒）。

## 7. 还没做 / 已知问题

- 锁屏、旋转、进程被回收后重进：还没验证过（切后台的黑屏已经修了，见 [solved.md](solved.md)）。
- 音频输出建立成功（`audio output default (44100 Hz, 2 channels, f32)`，`symphonia_format_ogg` 也有流），但没验过实际出声。
- 账号：仍是离线名（`--name`）；登录、皮肤、多账号都还没做。
- `sunrise-heartbeat` 在模拟器上会因网络超时报错（`https://telemetry.playsunrise.net/v1/live`），无害。
- **模拟器只能跑 x86_64 原生包。** MuMu（x86_64 + Intel houdini）装 arm64 包时整个 app 连 Adreno 的 `vulkan.kona.so` 都在翻译层上跑：启动 2–5 秒后在 渲染器初始化期间 SIGSEGV，三次崩溃 pc 各不相同（`0x933362c` / `0xc4552dc` / …），tombstone 直接写 `stack pointer is not in a rw map; likely due to stack overflow.`，而且崩的栈里同一个地址反复出现。这是翻译层的栈/寄存器语义问题，不是游戏代码。要在模拟器上测就得给 `pack/build.py --android` 加 `x86_64-linux-android` 目标（多一份 target JSON + abi `x86_64`）；否则只能上真机。
- 包体 751 MB 主要是资源（其中 `.ogg` 约 380 MB 本身就是压缩格式）。要上架得拆 Asset Delivery；用户不走 Play，暂时不管。
