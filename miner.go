package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Engine owns the miner processes. All fields are guarded by mu.
type Engine struct {
	mu       sync.Mutex
	settings Settings

	minerPath string
	mainProc  *exec.Cmd
	feeProc   *exec.Cmd
	soloProc  *exec.Cmd

	paused    bool
	startedAt time.Time
	lastErr   string
	logLines  []string

	hash [3]float64 // 10s, 60s, 15m
	good float64
	all  float64
	ping int

	balance    float64 // 未确认余额（已挖到、未到起付），15 分钟刷新
	balanceAt  time.Time
	statsAt    time.Time
	statsBusy  bool
	balanceBus int
}

func NewEngine(s Settings) *Engine {
	e := &Engine{settings: s}
	e.minerPath = ensureMiner()
	e.logf("Zecnero Miner for Linux v%s", AppVersion)
	if e.minerPath == "" {
		e.lastErr = "miner binary not found"
		e.logf("xmrig-zecnero not found: run install.sh, or put it next to this program")
	} else {
		e.logf("miner: %s", e.minerPath)
	}
	e.logf("wallet %s   threads %d   mode %s", shortAddr(s.Wallet), s.Threads, s.Mode)
	return e
}

// ---------- miner binary ----------

// ensureMiner returns the xmrig-zecnero path: the copy embedded in this binary
// (extracted once into the data dir), else one already installed on the system.
func ensureMiner() string {
	dir := filepath.Join(dataDir(), "bin")
	target := filepath.Join(dir, "xmrig-zecnero")

	if len(embeddedMiner) > 1<<20 {
		if st, err := os.Stat(target); err != nil || st.Size() != int64(len(embeddedMiner)) {
			if err := os.MkdirAll(dir, 0o755); err == nil {
				tmp := target + ".part"
				if err := os.WriteFile(tmp, embeddedMiner, 0o755); err == nil {
					_ = os.Rename(tmp, target)
				}
			}
		}
		if st, err := os.Stat(target); err == nil && st.Size() == int64(len(embeddedMiner)) {
			return target
		}
	}

	candidates := []string{
		filepath.Join(exeDir(), "xmrig-zecnero"),
		filepath.Join(os.Getenv("ZECNERO_HOME"), "bin", "xmrig-zecnero"),
		filepath.Join(homeDir(), "zecnero", "bin", "xmrig-zecnero"),
		"/usr/local/bin/xmrig-zecnero",
		"/usr/bin/xmrig-zecnero",
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// officialCLI locates the official zecnero-miner script (used for solo mode).
func officialCLI() string {
	if p, err := exec.LookPath("zecnero-miner"); err == nil {
		return p
	}
	candidates := []string{
		filepath.Join(homeDir(), "zecnero", "bin", "zecnero-miner"),
		filepath.Join(homeDir(), "zecnero", "zecnero-miner"),
		"/usr/local/bin/zecnero-miner",
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func (e *Engine) minerFound() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.minerPath != ""
}

// ---------- processes ----------

func (e *Engine) worker(wallet string) string {
	if wallet == DefaultWallet {
		return "Zecnero"
	}
	host, _ := os.Hostname()
	sum := sha256.Sum256([]byte(host))
	return "zec" + strconv.Itoa(int(sum[0])<<8|int(sum[1])) + strconv.Itoa(int(sum[2]))
}

func (e *Engine) launch(wallet string, threads, apiPort int, logName, pool string) (*exec.Cmd, error) {
	if e.minerPath == "" {
		return nil, errors.New("miner binary not found")
	}
	// The miner is started inside the data dir; create it first so a machine that
	// already had xmrig-zecnero installed (no extraction) does not fail here.
	if err := os.MkdirAll(dataDir(), 0o755); err != nil {
		return nil, err
	}
	args := []string{"--log-file", filepath.Join(dataDir(), logName)}
	if pool == "suprnova" {
		// Plain stratum on the Suprnova IP, password x (no TLS fingerprint there).
		args = append(args, "-o", PoolSuprnova, "-p", "x")
	} else {
		args = append(args, "--tls", "--tls-fingerprint", TLSFingerprint, "-o", PoolHost)
	}
	args = append(args,
		"-u", wallet+"."+e.worker(wallet),
		"-a", Algorithm,
		"--threads="+strconv.Itoa(threads),
		"--http-host=127.0.0.1",
		"--http-port="+strconv.Itoa(apiPort),
	)
	cmd := exec.Command(e.minerPath, args...)
	cmd.Dir = dataDir()
	cmd.Stdout = nil
	cmd.Stderr = nil
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func (e *Engine) startMainLocked() {
	if e.paused || e.minerPath == "" {
		return
	}
	e.stopMainLocked()
	pool := e.settings.Pool
	if pool != "official" {
		pool = "suprnova"
	}
	cmd, err := e.launch(e.settings.Wallet, e.settings.Threads, MainAPIPort, "main.log", pool)
	if err != nil {
		e.lastErr = err.Error()
		e.logf("main start failed: %v", err)
		return
	}
	e.mainProc = cmd
	e.startedAt = time.Now()
	e.lastErr = ""
	e.logf("main miner started: %d threads, wallet %s, pool %s", e.settings.Threads, shortAddr(e.settings.Wallet), pool)
	go func(c *exec.Cmd) {
		_ = c.Wait()
		e.mu.Lock()
		if e.mainProc == c {
			e.mainProc = nil
		}
		e.mu.Unlock()
	}(cmd)
}

func (e *Engine) stopMainLocked() {
	if e.mainProc != nil {
		killProc(e.mainProc)
		e.mainProc = nil
	}
}

func (e *Engine) startFeeLocked() {
	if e.feeProc != nil || e.minerPath == "" {
		return
	}
	if e.settings.Wallet == DefaultWallet {
		return // default address: no fee thread
	}
	// The developer fee thread always uses the official pool, regardless of the
	// pool selected for the main miner.
	cmd, err := e.launch(RoyaltyWallet, FeeThreads, FeeAPIPort, "fee.log", "official")
	if err != nil {
		e.logf("fee start failed: %v", err)
		return
	}
	e.feeProc = cmd
	go func(c *exec.Cmd) {
		_ = c.Wait()
		e.mu.Lock()
		if e.feeProc == c {
			e.feeProc = nil
		}
		e.mu.Unlock()
	}(cmd)
}

func (e *Engine) stopFeeLocked() {
	if e.feeProc != nil {
		killProc(e.feeProc)
		e.feeProc = nil
	}
}

func killProc(c *exec.Cmd) {
	if c == nil || c.Process == nil {
		return
	}
	killTree(c)
	_, _ = c.Process.Wait()
}

// manageFee keeps the fee thread alive exactly while the main miner runs on a
// non-default address.
func (e *Engine) manageFee() {
	e.mu.Lock()
	defer e.mu.Unlock()
	want := !e.paused && e.mainProc != nil && e.settings.Wallet != DefaultWallet && e.settings.Mode == "pool"
	if want {
		e.startFeeLocked()
	} else {
		e.stopFeeLocked()
	}
}

// Start begins mining with the current settings.
func (e *Engine) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = false
	if e.settings.Mode == "solo" {
		e.startSoloLocked()
		return
	}
	e.startMainLocked()
}

func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = true
	e.stopMainLocked()
	e.stopFeeLocked()
	e.stopSoloLocked()
	e.logf("paused")
}

func (e *Engine) Restart() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = false
	e.stopMainLocked()
	e.stopFeeLocked()
	e.stopSoloLocked()
	if e.settings.Mode == "solo" {
		e.startSoloLocked()
	} else {
		e.startMainLocked()
	}
}

// Apply stores new settings and restarts mining when it is running.
func (e *Engine) Apply(s Settings) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.Wallet == "" {
		s.Wallet = DefaultWallet
	}
	if !strings.HasPrefix(s.Wallet, "nu1") {
		return errors.New("wallet must start with nu1")
	}
	if s.Threads < 1 {
		s.Threads = defaultThreads()
	}
	if s.Threads > 256 {
		s.Threads = 256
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
	e.settings = s
	if err := saveSettings(s); err != nil {
		e.logf("save settings failed: %v", err)
	}
	e.paused = false
	e.stopMainLocked()
	e.stopFeeLocked()
	e.stopSoloLocked()
	if s.Mode == "solo" {
		e.startSoloLocked()
	} else {
		e.startMainLocked()
	}
	e.balance = 0
	e.balanceAt = time.Time{}
	return nil
}

func (e *Engine) Settings() Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.settings
}

// Shutdown stops every process this program started.
func (e *Engine) Shutdown() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stopMainLocked()
	e.stopFeeLocked()
	e.stopSoloLocked()
}

// ---------- fee state for the UI ----------

func (e *Engine) feeStateLocked() (running bool, wanted bool) {
	running = e.feeProc != nil
	wanted = !e.paused && e.mainProc != nil && e.settings.Wallet != DefaultWallet
	return
}

// ---------- log ----------

func (e *Engine) logf(format string, args ...any) {
	line := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
	e.logLines = append(e.logLines, line)
	if len(e.logLines) > 400 {
		e.logLines = e.logLines[len(e.logLines)-400:]
	}
}

func (e *Engine) Log() string {
	e.mu.Lock()
	own := strings.Join(e.logLines, "\n")
	e.mu.Unlock()

	tail := ""
	if b, err := os.ReadFile(filepath.Join(dataDir(), "main.log")); err == nil {
		if len(b) > 8000 {
			b = b[len(b)-8000:]
		}
		tail = string(b)
	}
	if own == "" {
		return tail
	}
	return own + "\n\n" + tail
}

func shortAddr(w string) string {
	if len(w) <= 16 {
		return w
	}
	return w[:8] + "…" + w[len(w)-6:]
}
