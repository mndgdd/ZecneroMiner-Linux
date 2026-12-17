# ZMR Zecnero Miner for Linux (x86_64)

Desktop and server miner for the Zecnero mobile/desktop mining lineup. One
self-contained binary: the official `xmrig-zecnero` miner is inside it, the window
is a local page served on `127.0.0.1`, and 19 languages are built in. On machines
without a desktop it falls back to a terminal interface.

## About ZMR

Zecnero (ZMR) is a fair-launch, CPU-mined privacy proof-of-work coin. Its mainnet launched on **December 12, 2026 at 16:00 UTC**; the testnet had been live since September 24, 2026.

- **Technology:** Zecnero is a fork of Zcash's Rust node Zebra and uses Zcash shielded addresses and zero-knowledge proofs. Payments are Orchard-only; mining rewards are the main transparent exception and must be shielded before they can be spent.
- **Mining algorithm:** RandomX v2 with Zecnero's own salt, `rx/zecnero2`. It is designed for ordinary CPUs, so a supported CPU can mine without an ASIC or GPU.
- **Supply:** The target cap is about 21 million ZMR. The protocol's final issuance is `20,999,993.5652 ZMR` after 30 halvings. The initial block reward is `6.25 ZMR`, halving every `1,680,000` blocks.
- **Early issuance:** Shortly after launch, only about 17,000 ZMR had been issued. At block `2,840`, total block subsidy was approximately `17,750 ZMR`, including the 3% founder stream; the miner share before pool fees was approximately `17,218 ZMR`.
- **Mining estimate:** An early-network estimate is about **0.2 ZMR per day per 1 kH/s**, before pool fees and difficulty changes. Actual earnings vary with network hashrate, difficulty, pool fees, uptime, and hardware efficiency.

## Download

- **Linux binary:** [zecnero-miner-gui](https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/zecnero-miner-gui) (x86_64, static)
- **Package (binary + installer + README):** [zecnero-miner-gui-linux-amd64.tar.gz](https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/zecnero-miner-gui-linux-amd64.tar.gz)
- **Release page:** [Latest Release](https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest)
- **Android APK:** [ZecneroMiner.apk](https://github.com/mndgdd/ZecneroMiner/releases/latest)
- **Windows:** [ZecneroMiner-Windows](https://github.com/mndgdd/ZecneroMiner-Windows)

## Features

* Pool mode: `stratum.zecnero.org:3334` (TLS, certificate pinned)
* Window: hashrate (10 s / 60 s / 15 min), ping, uptime, mined ZMR, log, wallet
  field, threads, pool/solo mode
* Minimize-friendly: the page can be minimized or closed; mining continues while
  the program runs, and **Pause / Stop** is always available
* Terminal mode (`--cli`) for servers and headless machines
* 19 languages: English, Español, Français, Deutsch, Português, Русский, 简体中文, 繁體中文, 日本語, 한국어, العربية, हिन्दी, Türkçe, Tiếng Việt, Bahasa Indonesia, Italiano, Nederlands, Polski, ไทย

---

## Install

```bash
curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
```

The script puts `zecnero-miner-gui` in `~/.local/bin` (or `/usr/local/bin` when
run as root), adds that directory to `PATH` in `~/.profile`, `~/.bashrc` and
`~/.zshrc` (only if it is not already there), and adds a menu entry. Upgrades
keep your settings.

After the first install, open a new shell once (or run `hash -r`), then the
command works from any directory:

```bash
zecnero-miner-gui --version        # global command
command -v zecnero-miner-gui       # where it landed
```

Manual install — put the binary somewhere on `PATH`:

```bash
tar -xzf zecnero-miner-gui-linux-amd64.tar.gz
sudo install -m 0755 zecnero-miner-gui /usr/local/bin/      # root: for all users
# or, without root:
mkdir -p ~/.local/bin && install -m 0755 zecnero-miner-gui ~/.local/bin/
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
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

## Screenshot

![Zecnero Miner running on Linux x86_64](docs/images/linux-running.png)


