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

## Features

* Pool mode with a pool selector:
  * **Suprnova** (default) — `51.89.7.224:8394` (`zmr.suprnova.cc:8394`, connected directly by IP so it works without a VPN), payout threshold **0.01 ZMR**
  * **Official pool** — `stratum.zecnero.org:3334` (TLS, certificate pinned), payout threshold **0.5 ZMR**
* Window: hashrate (10 s / 60 s / 15 min), ping, uptime, mined ZMR, log, wallet
  field, threads, pool selector, pool/solo mode; the mined balance refreshes every 15 minutes (on Suprnova it includes the estimated reward of the current round)
* Minimize-friendly: the page can be minimized or closed; mining continues while
  the program runs, and **Pause / Stop** is always available
* Terminal mode (`--cli`) for servers and headless machines
* 19 languages: English, Español, Français, Deutsch, Português, Русский, 简体中文, 繁體中文, 日本語, 한국어, العربية, हिन्दी, Türkçe, Tiếng Việt, Bahasa Indonesia, Italiano, Nederlands, Polski, ไทย

---

## Install

```bash
curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
```

## Which Linux

Both the program and the bundled miner are **statically linked** (no interpreter,
no `GLIBC_*` symbols), so one file runs on any x86_64 distribution.

| System | Compatibility | Notes |
| --- | --- | --- |
| Ubuntu 18.04+ / Debian 10+ (including WSL2) | ✅ Supported | Verified on Ubuntu 24.04 (WSL2, kernel 5.10): pinned pool TLS, accepted shares, pause/resume/quit and terminal mode |
| Fedora / RHEL 8+ / Rocky / Alma / CentOS Stream | ✅ Supported | Statically linked, so the glibc version does not matter |
| Arch / Manjaro | ✅ Supported | Statically linked |
| openSUSE Leap / Tumbleweed | ✅ Supported | Statically linked |
| Alpine (musl) | ✅ Supported | Run `apk add ca-certificates` first; without a desktop it uses `--cli` |
| Servers over SSH, no desktop | ✅ Supported (terminal mode) | Runs `--cli` by default; `--headless` plus `ssh -L 31337:127.0.0.1:31337` gives you the page |
| Any 32-bit x86 system (`i386`/`i686`) | ❌ Not supported | The official miner is published for x86_64 only |
| ARM64 (Raspberry Pi 4/5, Ampere, ARM VMs) | ❌ Not supported (no official miner) | xmrig itself runs on ARM: build `xmrig-zecnero` from source for linux/arm64, put it at `assets/xmrig-zecnero-arm64`, then `ARCH=arm64 ./build.sh` |

Requirements: `uname -m` must be `x86_64`, `ca-certificates` must be installed for
TLS to the pool, and a browser plus `xdg-open`/`gio` for the window. There is no
systemd unit on purpose — nothing runs in the background behind your back.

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

## Tutorial

### 1. Create a wallet address

Before starting mining, create a Zecnero wallet and copy its receiving address.

Web wallet: <a href="https://wallet.zecnero.org/" target="_blank" rel="noopener noreferrer">https://wallet.zecnero.org/</a>

The mining payout address is the long `nu1...` string shown on the **Receive** page.

1. Open the **Zecnero Wallet** app.
2. Confirm that the selected network is **Mainnet**.
3. Tap **Create wallet** to generate a new wallet address.
4. If you already have a wallet, tap **Import wallet** and restore it with your recovery phrase.
5. Back up the 24-word recovery phrase offline. The safest way is to handwrite all 24 English words on paper or in a notebook and keep it somewhere safe. If you keep it as a text file, do not store it in plain text: create a `.txt` file, write all 24 English words into it, compress it into an encrypted ZIP with a strong password, and only then upload the encrypted archive to cloud drives. To avoid forgetting the password, use a long, unique password that you can remember. After creating the encrypted ZIP, test it by entering the password several times and reopening the archive to confirm the password works and the file is not corrupted. To avoid forgetting the recovery phrase, keep the encrypted ZIP backup on different cloud drives or other storage locations. Never share the phrase or upload an unencrypted file.
6. Wait for the wallet to finish initial setup.

![Zecnero Wallet create wallet screen](docs/images/create-wallet.png)

### 2. Open the Receive page

After the wallet is created, open the receive page to obtain the deposit address.

1. On the wallet home screen, tap **Receive**.
2. Use **Receive** to obtain the deposit address.

![Zecnero Wallet Receive button](docs/images/receive-address.png)

### 3. Copy your wallet address

On the Receive page, copy the full ZMR address below the QR code. If the app shows a copy button, tap it; otherwise, long-press the address text and select **Copy**.

1. Confirm that the copied address matches the address shown on the screen.
2. Paste it into the miner's wallet address or reward address setting.
3. Verify the address again before starting mining.

![Copy the ZMR wallet address](docs/images/copy-wallet-address.png)

### 4. Paste the address and confirm mining is running

1. Start the miner with `zecnero-miner-gui`.
2. Paste the copied `nu1...` wallet address into the **Wallet address** field.
3. Set the number of main threads if needed.
4. Click **Save & apply**.
5. Click **Resume** to start mining.
6. If the `H/s` hashrate value is displayed and updating, the miner is running.

![Zecnero Miner for Linux running](docs/images/linux-running.png)

After opening the miner, it can continue running when the application window is minimized, so other applications can be used while mining.

Opening other programs will slow the miner down and reduce the displayed H/s, because every running program shares the same CPU. This is normal behavior. If the hashrate drops after opening another program, close that program and return to the miner to restore the hashrate. The hashrate is most stable when the miner is the only program actively running.

### Payout

Mining rewards are paid automatically once the accumulated balance reaches the selected pool's threshold: **0.01 ZMR** on Suprnova (default) or **0.5 ZMR** on the official pool. No manual withdrawal is required; the reward is sent directly to the mining address you filled in (your wallet address).

## Wallets and threads

* The wallet field must be a Zecnero address starting with `nu1`. Yours is used
  as the pool login; the worker name is derived from the machine name.
* Pool: **Suprnova** (default, 0.01 ZMR threshold) or **Official pool** (0.5 ZMR
  threshold). Switch it in the window (Save & apply) or with `pool official|suprnova`
  in `--cli`. The developer fee thread always uses the official pool.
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
| `~/.config/zecnero-miner-gui/settings.json` | wallet, threads, language, mode, pool |

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Window does not open | no desktop session: the program says so and starts `--cli`. Install a browser (`xdg-utils`) or use `--headless` + SSH forwarding. |
| "Connecting to pool…" forever | check outbound TCP 8394 (Suprnova) or 3334 (official pool), and that the system clock is right (TLS, official pool only). |
| `xmrig-zecnero not found` | you replaced the binary with a build that has no miner inside: run `install.sh`, or put the official `xmrig-zecnero` next to the program. |
| 0 H/s with accepted shares | CPU is throttled or the pool rejected the TLS pin because a proxy rewrites traffic. |
| Solo option does nothing | the official node is not installed; see above. |
| Some languages show boxes (□) | the browser has no font for that script, not a program problem: `apt install fonts-noto-cjk fonts-noto-core` (Debian/Ubuntu), `dnf install google-noto-sans-cjk-fonts google-noto-sans-fonts` (Fedora), `pacman -S noto-fonts noto-fonts-cjk` (Arch), `apk add font-noto font-noto-cjk` (Alpine). Text falls back to English if a language file cannot be loaded. |

## Releasing (for the repository owner)

```bash
./build.sh                       # produces dist/zecnero-miner-gui, dist/*.tar.gz, dist/SHA256SUMS
gh release create v1.0.0 dist/zecnero-miner-gui dist/zecnero-miner-gui-linux-amd64.tar.gz dist/SHA256SUMS
```

`install.sh` looks for the asset named `zecnero-miner-gui-linux-amd64.tar.gz` in
the newest release; the CI workflow in `.github/workflows/build.yml` builds the
same files on every tag.

## Important

Mine only on your own devices. Do not mine on a work or school computer, and do
not use rented or leased servers, because some server terms and conditions
prohibit mining.

## Notice

The Zecnero miner binary bundled here is the official release from
`downloads.zecnero.org` (mainnet-v1.0.0, SHA256 `19c2fbb3…35bd`), and belongs to
its authors. This window, installer and translations are offered as-is, without
warranty; mining earns nothing if the pool finds no blocks for your address.

