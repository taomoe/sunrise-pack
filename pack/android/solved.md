# 已修复的问题复盘

不改代码也能看懂的那种记录：症状、根因、修法。仍然生效的平台约束写在 [docs.md](docs.md) 里。

---

## 切后台再回来：黑屏 / 卡住

**症状**：按 HOME 或切到别的应用，再点回来，画面全黑（或最后一帧冻住），点屏幕没有任何反应；声音和游戏逻辑其实还活着（log 里还能看到音乐的新流、`Saving and pausing game...`）。

**原因**：Android 在 `onPause` 之后会销毁 SurfaceView 的 `ANativeWindow`，winit 把它报成 `ApplicationHandler::suspended`（`MainEvent::TerminateWindow`）。原来这条事件没人处理，于是：

1. 渲染器还持有那个 `VkSwapchainKHR`，而它背后的 `ANativeWindow` 已经没了；
2. 回来后 winit 发 `resumed` + `WindowEvent::Resized`，`resumed` 因为"窗口已经在"直接 return，`Resized` 只是拿**旧 surface** 重新 `configure`；
3. 之后每帧 `get_current_texture()` 都返回 `Lost` → `recreate_surface()` 也从**旧 native window 指针**建 surface → 永远拿不到帧。`draw_frame` 于是每帧 `Ok(false)`，既不报错也不画，看起来就是死住。

winit 的文档写得很直接：*"After being Suspended on Android applications must drop all render surfaces before Resumed."*

**解法**（都在 `android.patch` 里）：

- `Renderer::suspend_surface()`：`frame_gen.stop()` + `queue.wait()`，把 `surface` 和 `spare_surface` 一起丢掉，并置 `suspended = true`（`draw_frame` 见到它就早退，不再每帧去 acquire）。
- `Renderer::resume_surface(w, h)`：在没有 surface 时 `recreate_surface()`（此时 `raw_window_handle()` 拿到的是 `Resumed` 之后的**新** native window，这也是唯一能拿到新窗口的时机），再 `resize()` 跟着新尺寸配置一遍。失败就保持 `suspended`，不会去画一个没有 surface 的帧。
- `ClientGame::suspended()` / `Loading::suspended()` / `App::suspended()`：把事件转下去。
- `resumed()` 里"窗口已经在"的那条分支改成 `resume_from_suspend()`：重建 surface、刷新 `resize_state`、`previous = now`（否则时间差会把游戏一帧跳到很久以后）、`request_redraw()`。

**顺带记住**：`window_handler.rs` 里的 `resumed()` 有两条路——第一次建窗口（`window.0.is_none()`）和从后台回来（`window.0.is_some()`）。凡是改窗口/渲染器初始化的东西，两个都要看。

## 点屏幕没反应（标题画面）

最初 APK 能进标题画面，但点 "Continue" 毫无反应。

**原因**：游戏整个代码库没有处理 `WindowEvent::Touch` 的地方 —— 上游本来只考虑鼠标键盘，安卓的触摸事件到 `window_event` 就没人接了。

**修法**：`mods/_android/touch`（`pack/android/android.patch` 之外，属于 mod）。它用 `HEAD` mixin 钩住
`window_handler` 的 `window_event`，把触摸翻成鼠标注入（菜单）或摇杆/按钮/转视角（世界里）。细节见
docs.md 第 6 节。

## `out of TLS keys`（一进世界就 SIGABRT）

症状、根因、修法都写在 docs.md 第 5 节 —— 因为它的结论（自定义 target JSON + `-Z build-std`）是**每次构建都要用**的，
不算历史问题。这里只记两个当时的弯路：

- 一开始怀疑是 MuMu 的 arm64 翻译层（houdini）。用只含 `android-activity` 的最小 cdylib、x86_64 原生跑一遍就否掉了。
- target JSON 一开始叫 `aarch64-linux-android-tls`，编译直接挂在 `cpufeatures` 之类写的
  `[target.aarch64-linux-android.dependencies]` 上。**JSON 的文件名必须还是官方 target 名。**

## 原生 mod 找不到（`/system/bin/sunrise-native-mods`）

日志：`Compiled native mods cannot be loaded: appleskin ... /system/bin/sunrise-native-mods: No such file or directory (os error 2)`。

**原因**：`sunrise-mod-package` 的 `runtime.rs` 用 `current_exe()` 的目录找 `sunrise-native-mods`；安卓的
`current_exe()` 是 `/system/bin/app_process64`，而包在 `files/` 下。

**修法**：先看 exe 旁边，`beside.is_dir()` 不成立就退到 `current_dir()/sunrise-native-mods`（安卓上 cwd 就是 `files/`）。

## 改了 mod 但设备上没生效（首启不重新解包）

**原因**：解包版本戳只看资源版本，改 mod 不改资源，于是跳过解包，启动时报
`touch_android ... No such file or directory`。

**修法**：版本戳变成 `"{资源版本}-{native-mods.list 的 FNV64}"`，并且在解包前先清掉 `sunrise-native-mods`。

### 后半截：文件集合没变，戳就没变 → 启动 abort

**症状**：装上新 APK，第一步闪一下就退出（进程活 4 秒左右），logcat 里：

```
sunrise: Compiled native mods cannot be loaded:
touch_android 0.3.0 (Client, built-in) requires its code package at
 /data/data/<pkg>/files/sunrise-native-mods/touch_android; found touch_android 0.1.0 (Client, built-in)
RustStdoutStderr: thread '<unnamed>' panicked at jni-0.22.4/src/vm/java_vm.rs:1349:5:
RustStdoutStderr: assertion `left == right` failed  left: 2  right: 0
RustStdoutStderr: fatal runtime error: thread local panicked on drop, aborting
```

**原因**：上一版栈的哈希只覆盖 `native-mods.list` 的**文件名**。mod 改内容/升版本号时文件集合完全一样，
`"{资源版本}-{list 的 FNV64}"` 不变 → 判定 "already unpacked" → 设备上还是旧包（0.1.0），
而可执行文件里编进去的是 0.3.0，运行时直接判死。那个 jni 断言和 abort 只是尾巴：panic 展开时
`AttachGuard` 计数不为 0，TLS 析构里二次 panic。**重装 APK 也不会好**，得 `adb shell pm clear <pkg>`
（或卸载重装）把 `files/` 清掉。

**修法**：`pack/android/crate/src/lib.rs` 的 `stamp_bytes()` —— 哈希 `native-mods.list` **加上它列的每个文件的字节**
（2 MB 出头，开机一遍不影响启动时间）。这样 mod 内容一改戳就变，包会重解。
