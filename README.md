# Zecnero Miner for Linux

A desktop miner for **Zecnero (ZMR)** on Linux x86_64. One self-contained binary:
the official `xmrig-zecnero` miner is inside it, the window is a local page served
on `127.0.0.1`, and 19 languages are built in. On machines without a desktop it
falls back to a terminal interface.

* Pool mode: `stratum.zecnero.org:3334` (TLS, certificate pinned)
* Window: hashrate, shares, ping, uptime, mined ZMR, log, wallet field, threads
* Minimize-friendly: the page can be minimized or closed; mining continues while
  the program runs, and **Pause / Stop** is always available
* Terminal mode (`--cli`) for servers and headless machines

中文说明见下方 [中文](#中文说明)。

---

## Install

```bash
curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
```

The script puts `zecnero-miner-gui` in `~/.local/bin` (or `/usr/local/bin` when
run as root), adds a menu entry, and keeps your settings on upgrades.

Manual install:

```bash
tar -xzf zecnero-miner-gui-linux-amd64.tar.gz
sudo install -m 0755 zecnero-miner-gui /usr/local/bin/
zecnero-miner-gui
```

Build it yourself:

```bash
sudo apt install -y golang-go curl xz-utils     # or your distro's equivalent
./build.sh            # downloads the official miner, verifies SHA256, builds dist/
```

`build.sh` needs Go 1.21+ and `xz`. It checks the miner tarball against
`19c2fbb3…35bd` (see `build.sh`) before embedding it.

## Which Linux

Both the program and the bundled miner are **statically linked** (no interpreter,
no `GLIBC_*` symbols), so one file runs on any x86_64 distribution: Debian/Ubuntu,
Fedora/RHEL, Arch, openSUSE, Alpine, and WSL2. Verified on Ubuntu 24.04 under WSL2
(kernel 5.10): pool TLS with the pinned certificate, accepted shares,
pause/resume/quit and terminal mode all work.

Requirements:

* x86_64 (`uname -m` = `x86_64`) — the official miner exists only for that CPU
* `ca-certificates` for TLS to the pool (minimal images often lack it; `install.sh` warns)
* for the window: any browser plus `xdg-open`/`gio`; otherwise it uses `--cli`
  or `--headless`. There is no systemd unit on purpose — nothing runs in the
  background behind your back.

## Use

| Command | What it does |
| --- | --- |
| `zecnero-miner-gui` | opens the window (a browser tab at `http://127.0.0.1:31337/`) |
| `zecnero-miner-gui --cli` | terminal interface, no browser at all |
| `zecnero-miner-gui --headless` | serves the page without opening a browser |
| `zecnero-miner-gui --no-start` | opens the window without starting mining |
| `zecnero-miner-gui --port 8080` | another local port |
| `zecnero-miner-gui --version` | version |

Closing the tab does not stop mining; the program keeps running in the terminal
that started it. Stop mining with the **Pause** button, the **Quit** button, or
Ctrl+C in that terminal. Starting the program again just re-opens the page.

On a server over SSH:

```bash
zecnero-miner-gui --headless
# then, on your own computer:
ssh -L 31337:127.0.0.1:31337 user@server
# and open http://127.0.0.1:31337/
```

The page listens on `127.0.0.1` only, and every state-changing request needs a
header a foreign website cannot set, so nothing on the internet can drive it.

## Wallets and threads

* The wallet field must be a Zecnero address starting with `nu1`. Yours is used
  as the pool login; the worker name is derived from the machine name.
* Threads: half of the logical cores by default, even numbers only (RandomX
  likes one thread per 2 MB of L3 cache).
* Solo mining is not re-implemented here: it needs the official node
  (`zecnerod`), the bridge and the official mining key. Install it with
  `https://downloads.zecnero.org/mainnet/install-miner.sh` and use
  `zecnero-miner mode solo`; this program's Solo option only switches that
  installation on and off, and payouts then go to the official mining key
  (`~/zecnero/MINING-KEY.txt`).

## Files

| Path | Contents |
| --- | --- |
| `~/.local/share/zecnero-miner-gui/bin/xmrig-zecnero` | the miner, extracted from this binary on first run |
| `~/.local/share/zecnero-miner-gui/main.log` | miner log (also shown in the window) |
| `~/.config/zecnero-miner-gui/settings.json` | wallet, threads, language, mode |

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Window does not open | no desktop session: the program says so and starts `--cli`. Install a browser (`xdg-utils`) or use `--headless` + SSH forwarding. |
| "Connecting to pool…" forever | check outbound TCP 3334, and that the system clock is right (TLS). |
| `xmrig-zecnero not found` | you replaced the binary with a build that has no miner inside: run `install.sh`, or put the official `xmrig-zecnero` next to the program. |
| 0 H/s with accepted shares | CPU is throttled or the pool rejected the TLS pin because a proxy rewrites traffic. |
| Solo option does nothing | the official node is not installed; see above. |

## Releasing (for the repository owner)

```bash
./build.sh                       # produces dist/zecnero-miner-gui, dist/*.tar.gz, dist/SHA256SUMS
gh release create v1.0.0 dist/zecnero-miner-gui dist/zecnero-miner-gui-linux-amd64.tar.gz dist/SHA256SUMS
```

`install.sh` looks for the asset named `zecnero-miner-gui-linux-amd64.tar.gz` in
the newest release; the CI workflow in `.github/workflows/build.yml` builds the
same files on every tag.

## Notice

The Zecnero miner binary bundled here is the official release from
`downloads.zecnero.org` (mainnet-v1.0.0, SHA256 `19c2fbb3…35bd`), and belongs to
its authors. This window, installer and translations are offered as-is, without
warranty; mining earns nothing if the pool finds no blocks for your address.

---

## 中文说明

**Zecnero（ZMR）Linux 图形界面矿工**，单文件：官方 `xmrig-zecnero` 已经编译进程序里，
界面是 `127.0.0.1` 上的本地页面，19 种语言内置；没有桌面环境的机器自动进入终端模式。

### 安装

```bash
curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
```

装好后命令行输入 `zecnero-miner-gui` 即可；也可以在应用菜单里点“Zecnero Miner”。
手动安装：下载 `zecnero-miner-gui-linux-amd64.tar.gz`，解压后把二进制放进
`/usr/local/bin`。自己编译用 `./build.sh`（需要 Go 1.21+ 与 xz，脚本会自动下载官方
矿工并校验 SHA256）。

### 支持哪些 Linux

程序和内置矿工都是**静态链接**（没有解释器、没有 `GLIBC_*` 符号），同一个文件在
x86_64 的 Debian/Ubuntu、Fedora/RHEL、Arch、openSUSE、Alpine、WSL2 上都能直接运行。
已在 Ubuntu 24.04（WSL2，内核 5.10）实测：带固定证书的矿池 TLS、份额、
暂停/恢复/退出、终端模式全部正常。

要求：

* x86_64（`uname -m` 为 `x86_64`），官方矿工只有这一种架构
* 装了 `ca-certificates`（精简镜像常常没有，`install.sh` 会提示）
* 想要窗口就需要浏览器和 `xdg-open`/`gio`，否则自动用 `--cli` 或 `--headless`；
  故意不装 systemd 服务，不会在你看不见的地方后台常驻

### 使用

* `zecnero-miner-gui`：打开窗口（浏览器标签 `http://127.0.0.1:31337/`），可以最小化；
  关掉标签不影响挖矿，程序还在终端里跑。
* `--cli`：纯终端界面（服务器、无桌面系统）；`--headless`：只开页面不开浏览器，
  配合 `ssh -L 31337:127.0.0.1:31337` 远程查看；`--no-start`：先开页面不挖矿。
* 页面上有：算力（10 秒 / 60 秒 / 15 分钟）、份额、延迟、运行时长、矿池已挖、
  钱包输入、线程、矿池/单挖模式、日志。暂停 / 重启 / 退出都在页面上。

### 钱包与线程

* 钱包必须是 `nu1` 开头的 Zecnero 地址。
* 线程默认取逻辑核心数的一半，且只给偶数（RandomX 每个线程约需 2 MB 三级缓存）。

### 单挖（solo）

本程序不重复实现节点：单挖需要官方 `zecnerod` 节点、bridge 和官方挖矿密钥。
先执行 `curl -fsSL https://downloads.zecnero.org/mainnet/install-miner.sh | bash`，
再在页面里选 Solo（或命令行 `zecnero-miner mode solo`）。此时收益进入官方挖矿密钥
（`~/zecnero/MINING-KEY.txt`），不是页面上填的钱包。

### 说明

* 只监听 `127.0.0.1`，改状态的请求需要自定义请求头，外部网页无法操控。
* 内置矿工是官方发行版（mainnet-v1.0.0，SHA256 `19c2fbb3…35bd`），版权归其作者。
* 本程序按现状提供，不承诺收益。

