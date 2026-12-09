这是一个sunrise整合包mod构建工作流
任何修改都不用跑测试和编译！
mod的mixin由./pack自动注入，不需要修改任何src下的上游代码！
代码中不需要写任何注释
修改代码后进行git提交，提交使用fix、feat等前缀，对mod的修改注明mod名称如feat(touch_android): xxx

构建缓存（`.src/target`）要复用，不要每次清理：
- cargo 自己按指纹增量编译，改一个 mod 只重编相关 crate；全量编 aarch64 debug 要 ~14 分钟、占 ~18 GB，清一次后面每次都要付这个钱。
- 只有磁盘真的告急（`df -h /c` 见底）时才清，优先清可重建且便宜的：
  - `target/debug/incremental`、`target/aarch64-linux-android/debug/incremental`（纯缓存，删了只慢一点）
  - `target/release`、`target/aarch64-linux-android/release`（要出 release 包时会重编）
  - `target/debug`（桌面构建产物，`.output/desktop-debug` 里的 exe 不受影响）
  - 别删 `target/aarch64-linux-android/debug/deps` 和 `target/<target>/debug/.fingerprint`：那等于全量重编。

`pack/cache` 里可复用的是 `jars/`、`repos/`（mod 仓库的浅 clone）、`mods/`（从各仓库取出的那一个 mod），
只有 mixin 工作区每次构建重新生成、构建结束就删；`.output` 在项目根目录。

mod 源码在 `mods/` 里，那是独立的一个 git 仓库，本仓库不提交它。`mods/mods.def` 一行一个链接，
构建时浅克隆（`--depth=1`）到 `pack/cache/repos`，再把其中的那个 mod 复制到 `pack/cache/mods`；
一个链接（`/tree/<分支或commit>[/<目录>]` 也可以）的范围里必须正好有一份 `sunrise-mod.toml`，一个链接一个 mod；
同一仓库的多个链接共用一个浅 clone，构建只 fetch 缓存里缺的 commit（最新用 `git ls-remote` 判断）。
`pack/build.py` 扫描 `mods/` 与 `pack/cache/mods` 下任意深度的 `sunrise-mod.toml`；只有名字为
`_android` 的目录是 Android 包专用（PC 构建跳过），`-android` 之类的名字没有特殊含义。
