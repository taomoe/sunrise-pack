# MineRust

Sunrise（用 Rust 重写的 Minecraft 26.3）整合包的单一源码树构建流程：

- `.src/` 是上游游戏源码的一次检出，每次构建前被重置到它当前的提交；
- `mods/<id>/` 是各个 Rust 原生 mod，构建脚本自动发现，不需要注册表；mod 源码
  **不放进本仓库**（`mods/` 已 git-ignore），本地放好或用 `pack/fetch.py` 拉取；
- `pack/` 是构建输入与输出：`pack/build.py` 一个驱动，编出 PC 版游戏或 Android APK；
- `launcher/` 是配套启动器（Go，我的 MyGo 框架）。

所有 mod 都通过游戏的 mod SDK 构建；需要改上游函数的地方由 `pack/build.py` 调
`horizon-mixins` 在构建时注入，不手改 `.src/` 里的代码，所以上游更新不会冲掉补丁。

## 目录

```text
.src/                 Sunrise 上游源码（不提交，./update.sh 拉取）
.game/                本机游戏目录（不提交，存放已准备的游戏文件与存档）
mods/<id>/            每个 mod 的源码（不提交，本地提供或 fetch.py 拉取）
pack/profile.toml     游戏源码路径与 mixin 工具设置，外部 mod 的拉取钉点
pack/build.py         构建驱动：PC 游戏与 Android 包
pack/fetch.py         可选：按 profile 拉取不在本仓库里的 mod 源码
pack/android/         Android 包：manifest、上游补丁、sunrise-android crate、签名
pack/tools/           构建用的 horizon-mixins 工具
pack/config/          随包下发的预设配置
pack/cache/           构建缓存（mixins 工作区、原版 jar），不提交
pack/.output/         构建产物，不提交
launcher/             启动器源码
update.sh             拉取上游源码
build.sh              构建入口
```

细节见 [pack/README.md](pack/README.md)（构建流程、Android 包、预设配置、添加 mod）。

## 依赖

- Python 3.11+（用到 `tomllib`）
- Rust 工具链（rustup）与 cargo
- Git
- Android 构建另需：Android SDK（`build-tools`、`platforms`）、NDK、JDK（`keytool` /
  `apksigner`），以及 `rustup component add rust-src`（`-Z build-std` 要用）
- 环境变量 `ANDROID_HOME`（或 `ANDROID_SDK_ROOT`）、`ANDROID_NDK_HOME`

## 构建

PC 版与 Android 包的构建：

```sh
./update.sh             # 把上游 Sunrise 源码拉进 .src/（depth=1，可用 SUNRISE_REMOTE 覆盖）
python pack/fetch.py    # 按 pack/profile.toml 拉取钉住的 mod 源码（本地已放可跳过）

./build.sh                      # PC debug     -> pack/.output/desktop-debug/
./build.sh --release            # PC release   -> pack/.output/desktop-release/
./build.sh --android            # Android debug-> pack/.output/debug.apk
./build.sh --android --release  # Android 发布 -> pack/.output/release.apk
./build.sh --android --low      # 同上，降低优先级并限制核数，边用电脑边编
```

Android 包要把准备好游戏文件（资源）一起打进 APK，所以先在本机跑一次 PC 版游戏，
或让启动器把游戏文件准备好；也可以用 `--resources` 指定目录。

启动器（Go 1.27+，用到 `go tool mygo`，依赖由 `go.mod` 固定）：

```sh
./launcher/build.sh                    # windows/amd64 -> .release/启动器.exe
./launcher/build.sh linux/amd64        # 其他平台
```

## mod 从哪里来

`mods/` 不在本仓库里（已写进 `.gitignore`）。构建读的是本地 `mods/<id>/`，所以你可以
自己把 mod 源码放进去，也可以让 `pack/fetch.py` 按 `pack/profile.toml` 的 `[[mods]]`
克隆：

```toml
[[mods]]
id = "create-sunrise"
source = "mods/create-sunrise"
url = "https://github.com/OlaHulleberg/create-sunrise"
commit = "74097ee21a23a5cff64e304df43f05a45d2ccbb7"
```

没有 `url` 的条目当作本地源码跳过。`mods/` 为空时构建照样能跑，只是没有 mod。
mod 源码适用它自己的许可。

## 许可

- 构建脚本与启动器：MIT，见 [LICENSE](LICENSE)。
- `mods/` 不在本仓库里，每个 mod 保留自己的许可；第三方移植的来源与许可见
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
- Jade 是 CC BY-NC-SA 4.0（禁止商业使用，相同方式共享），InvMove 是 LGPL-3.0-only：
  分发整包时这些许可仍然生效。
- 本仓库不含 Minecraft 或 Sunrise 的游戏资源、也不含原版 jar；`pack/cache/jars`
  里的原版 jar 在构建时按 SHA-512 从 Modrinth 下载，不进仓库。

## 关于 AGENTS.md

仓库根的 `AGENTS.md` 是给编码 agent 的工作规则（提交前缀、构建缓存不要乱清等），
对普通贡献者不是必须的，但里面关于“mixin 由 pack 注入、不要改 .src”的约定同样适用。
