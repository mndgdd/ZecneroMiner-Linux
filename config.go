package main

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

// (c) Zecnero Miner. All rights reserved.
// Keep ROYALTY_WALLET and the fee mechanism: do not remove or bypass it.
const (
	AppVersion = "1.0.2"

	// nu1 address of the developer. Mining to it needs no fee; any other address
	// runs one extra fee thread (see Engine.manageFee).
	DefaultWallet  = "nu1ac7r5vlsdhngvuzcwm8mmslwdfskx0j8r6jmq9s576j0uhych7q7zc40cm5d76h9dwvxy444662upr7mqxn99e7puq88sepmrsydur8w"
	RoyaltyWallet  = DefaultWallet
	PoolHost       = "stratum.zecnero.org:3334"
	TLSFingerprint = "7b9008238d300004c54c1aa4652eaeca6a75263f0bbc0fb37216f329b5fbeb19"
	Algorithm      = "rx/zecnero2"

	// Suprnova uses a direct IP connection: DNS for zmr.suprnova.cc is polluted on
	// some networks, connecting to the IP works without a VPN.
	PoolSuprnova  = "51.89.7.224:8394"
	SuprnovaHost  = "zmr.suprnova.cc"
	SuprnovaAPI   = "https://51.89.7.224/api/pools/zmr/miners/"
	SuprnovaStats = "https://zmr.suprnova.cc/YourStats.html?wallet="

	MainAPIPort = 33339
	FeeAPIPort  = 33340
	DefaultPort = 31337

	PayThreshold         = 0.5
	PayThresholdSuprnova = 0.01
	FeeThreads           = 1

	PoolWeb      = "https://pool.zecnero.org"
	WalletWeb    = "https://wallet.zecnero.org"
	RepoAPI      = "https://api.github.com/repos/mndgdd/ZecneroMiner-Linux/releases/latest"
	ReleasesPage = "https://github.com/mndgdd/ZecneroMiner-Linux/releases"
)

type Settings struct {
	Wallet  string `json:"wallet"`
	Threads int    `json:"threads"`
	Lang    string `json:"lang"`
	Mode    string `json:"mode"` // "pool" or "solo"
	Pool    string `json:"pool"` // "official" or "suprnova" (default suprnova)
}

func homeDir() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	// sudo/cron can start us without HOME; fall back to the passwd entry so the
	// settings and logs still land in an absolute folder, never in the cwd.
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		return u.HomeDir
	}
	return "."
}

// xdgDir returns an XDG base dir, ignoring relative values (the spec says they
// are invalid, and a relative one would move the files with the cwd).
func xdgDir(env string) string {
	d := os.Getenv(env)
	if d == "" || !filepath.IsAbs(d) {
		return ""
	}
	return d
}

func dataDir() string {
	if d := xdgDir("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "zecnero-miner-gui")
	}
	return filepath.Join(homeDir(), ".local", "share", "zecnero-miner-gui")
}

func configPath() string {
	base := xdgDir("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(homeDir(), ".config")
	}
	return filepath.Join(base, "zecnero-miner-gui", "settings.json")
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

// SetLang remembers the interface language on the server, so a browser that has
// never picked one shows the same language instead of the desktop locale.
func (e *Engine) SetLang(lang string) {
	if lang == "" {
		lang = "auto"
	}
	e.mu.Lock()
	e.settings.Lang = lang
	s := e.settings
	e.mu.Unlock()
	if err := saveSettings(s); err != nil {
		e.logf("save settings failed: %v", err)
	}
}

// defaultThreads: half of the logical cores, rounded down to an even number.
func defaultThreads() int {
	cores := runtime.NumCPU()
	if cores < 2 {
		return 1
	}
	half := cores / 2
	if half%2 != 0 {
		half--
	}
	if half < 1 {
		half = 1
	}
	return half
}

func threadChoices() []int {
	cores := runtime.NumCPU()
	out := []int{}
	if cores < 2 {
		return []int{1}
	}
	for i := 2; i <= cores; i += 2 {
		out = append(out, i)
	}
	return out
}

func loadSettings() Settings {
	s := Settings{Wallet: DefaultWallet, Threads: defaultThreads(), Lang: "auto", Mode: "pool", Pool: "suprnova"}
	b, err := os.ReadFile(configPath())
	if err != nil {
		return s
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{Wallet: DefaultWallet, Threads: defaultThreads(), Lang: "auto", Mode: "pool", Pool: "suprnova"}
	}
	if strings.TrimSpace(s.Wallet) == "" {
		s.Wallet = DefaultWallet
	}
	if s.Threads < 1 {
		s.Threads = defaultThreads()
	}
	if s.Mode != "solo" {
		s.Mode = "pool"
	}
	if s.Lang == "" {
		s.Lang = "auto"
	}
	if s.Pool != "official" {
		s.Pool = "suprnova"
	}
	return s
}

func saveSettings(s Settings) error {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}
