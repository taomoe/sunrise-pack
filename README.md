# MineRust

Sunrise（用 Rust 重写的 Minecraft 26.3）整合包的单一源码树构建流程：

- `.src/` 是上游游戏源码的一次检出，每次构建前被重置到它当前的提交；
- `mods/<id>/` 是各个 Rust 原生 mod，构建脚本自动发现；mod 源码 **不放在本仓库**：
  整合包源码是独立的 mods 仓库，克隆到 `mods/`，别人的 mod 则由它里面的 `mods.def`
  在构建时从各自的仓库拉到缓存；
- `pack/` 是构建输入与输出：`pack/build.py` 一个驱动，编出 PC 版游戏或 Android APK。

所有 mod 都通过游戏的 mod SDK 构建；需要改上游函数的地方由 `pack/build.py` 调
`horizon-mixins` 在构建时注入，不手改 `.src/` 里的代码，所以上游更新不会冲掉补丁。

## 目录

```text
.src/                 Sunrise 上游源码（不提交，./update.sh 拉取）
.game/                本机游戏目录（不提交，存放已准备的游戏文件与存档）
mods/                 整合包 mod 源码（独立 git 仓库，clone 到这里，不提交）
  mods.def            一行一个链接：别人的 mod 仓库（构建时拉到 pack/cache/mods）
  <id>/               两个包都会构建的 mod
  _android/<id>/      只构建进 Android 包的 mod
pack/build.py         构建驱动：PC 游戏与 Android 包
pack/android/         Android 包：manifest、上游补丁、sunrise-android crate、签名
pack/tools/           构建用的 horizon-mixins 工具
pack/config/          随包下发的预设配置
pack/cache/           构建缓存（原版 jar、拉下来的 mod 仓库），不提交
.output/             构建产物，不提交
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

git clone <mods 仓库地址> mods   # 首次：取整合包的 mod 源码

./build.sh                      # PC debug     -> .output/desktop-debug/
./build.sh --release            # PC release   -> .output/desktop-release/
./build.sh --android            # Android debug-> .output/debug.apk
./build.sh --android --release  # Android 发布 -> .output/release.apk
./build.sh --android --low      # 同上，降低优先级并限制核数，边用电脑边编
```

Android 包要把准备好游戏文件（资源）一起打进 APK，所以先在本机跑一次 PC 版游戏
把文件准备好；也可以用 `--resources` 指定目录。

## mod 从哪里来

mod 源码不在本仓库里，而是本整合包自己的一个仓库：把它克隆到 `mods/` 就能复现构建。

```sh
git clone <mods 仓库地址> mods
```

构建时 `pack/build.py` 从两个地方收集 mod：

- `mods/` 本身：自己的 mod 就是普通目录，`<id>/` 两个目标都构建，`_android/<id>/`
  只构建进 Android 包（PC 构建跳过任何名字为 `_android` 的目录，`-android` 这类名字
  没有特殊含义）；
- `pack/cache/mods/`：`mods/mods.def` 里列出的别人的仓库，构建时浅克隆（`--depth=1`）
  到缓存。**一行链接就是一个 mod**，链接指向的范围（仓库根，或 `/tree` 指定的子文件夹）
  里必须只有一份 `sunrise-mod.toml`，构建只从它构建出这一个 mod。

```text
# 一行一个链接；空行和 # 开头的行会被忽略
# 固定 commit 就把它写进链接
https://github.com/arismoko/horizon-rust-mods/tree/76e10db34981cfda7cdde8eb2c67ae6fbde62645
# 不写 commit 就是默认分支最新
https://github.com/OlaHulleberg/create-sunrise
# 分支或子文件夹：/tree/<分支或commit>/<目录>
https://github.com/arismoko/sunrise-ports/tree/sunrise/armorhud
```

- 链接的范围里有零份或多份 `sunrise-mod.toml` 都会报错：一个链接只能出一个 mod；
- 同一个仓库的多条链接（比如 sunrise-ports 的几个子目录）共用一个浅 clone；每次构建用
  `git ls-remote` 判断最新，只有缓存里缺的 commit 才 `fetch`，所以重复构建几乎不下载；
- 缓存里的目录名取链接里的子文件夹路径，没有子文件夹就用仓库名；路径里带 `_android`
  （如 `/tree/main/_android/touch`）就只进 Android 包；
- 删掉一行后，缓存里对应的 clone 和 mod 下次构建会被清掉。

`pack/build.py` 没有注册表，也没有单独的 mod 列表文件（除了那个 `mods.def`）；
`mods/` 为空时构建也能跑，只是没有 mod。
