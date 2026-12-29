package main

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// xmrig's /2/summary, reduced to what the window shows.
type summaryResp struct {
	Hashrate struct {
		Total []float64 `json:"total"`
	} `json:"hashrate"`
	Results struct {
		SharesGood  float64 `json:"shares_good"`
		SharesTotal float64 `json:"shares_total"`
	} `json:"results"`
	Connection struct {
		Ping int `json:"ping"`
	} `json:"connection"`
}

type poolResp struct {
	Miner struct {
		Balance float64 `json:"balance"`
	} `json:"miner"`
}

var httpClient = &http.Client{Timeout: 4 * time.Second}

func fetchSummary(port int) (*summaryResp, error) {
	resp, err := httpClient.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/2/summary")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var s summaryResp
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// fetchPoolBalance asks the pool what the address has mined so far (ZMR).
func fetchPoolBalance(wallet, pool string) (float64, error) {
	if len(wallet) < 60 {
		return 0, nil
	}
	if pool == "suprnova" {
		return fetchSuprnovaBalance(wallet)
	}
	resp, err := httpClient.Get(PoolWeb + "/api/miner/" + wallet)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	var p poolResp
	if err := json.Unmarshal(b, &p); err != nil {
		return 0, err
	}
	return p.Miner.Balance / 1e8, nil
}

// fetchSuprnovaBalance calls the Suprnova public stats API directly by IP with a
// Host header: no domain SNI (blocked on some networks) and no VPN needed. The
// certificate is issued for *.suprnova.cc, so this one dedicated client skips
// verification; every other request keeps the default strict TLS settings.
func fetchSuprnovaJSON(url string) (map[string]json.RawMessage, error) {
	b, err := fetchSuprnovaRaw(url)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func fetchSuprnovaRaw(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Host = SuprnovaHost
	req.Header.Set("User-Agent", "ZecneroMinerLinux/"+AppVersion)
	client := &http.Client{
		Timeout: 12 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, io.ErrUnexpectedEOF
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func rawNum(m map[string]json.RawMessage, key string) (float64, bool) {
	raw, ok := m[key]
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.Trim(strings.TrimSpace(string(raw)), `"`), 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// The displayed balance is the sum of the first two cards on the pool's Payouts
// tab: Credit Last Round (newest credit) + Credits 24h (sum of the credit list).
// Showing only the unconfirmed balance moved too slowly, so the UI shows this.
func fetchSuprnovaBalance(wallet string) (float64, error) {
	m, err := fetchSuprnovaJSON(SuprnovaAPI + wallet)
	if err != nil {
		return 0, err
	}
	// pendingBalance / unconfirmedBalance are strings like "0.0000000000"
	credits24 := 0.0
	if v, ok := rawNum(m, "pendingBalance"); ok && v > credits24 {
		credits24 = v
	}
	if v, ok := rawNum(m, "unconfirmedBalance"); ok && v > credits24 {
		credits24 = v
	}
	lastRound := 0.0
	if b, err := fetchSuprnovaRaw(SuprnovaAPI + wallet + "/payments"); err == nil {
		var list []map[string]json.RawMessage
		if json.Unmarshal(b, &list) == nil {
			sum := 0.0
			gotLast := false
			for _, it := range list {
				a, ok := rawNum(it, "amount")
				if !ok || a <= 0 {
					continue
				}
				// only entries inside the 24h window count
				if raw, ok := it["created"]; ok {
					var s string
					if json.Unmarshal(raw, &s) == nil {
						if t, err := time.Parse("2006-01-02T15:04:05.000Z", s); err == nil && time.Since(t) > 24*time.Hour {
							continue
						}
					}
				}
				kind := "Credit"
				if raw, ok := it["type"]; ok {
					var s string
					if json.Unmarshal(raw, &s) == nil {
						kind = s
					}
				}
				if strings.EqualFold(kind, "Credit") {
					sum += a
					// the API lists the newest entry first; the newest Credit is
					// the "Credit Last Round" card
					if !gotLast {
						lastRound = a
						gotLast = true
					}
				}
				// Debit = payout already sent; the site shows it in its own
				// "Payouts 24h" card, so it is not part of Credits 24h
			}
			if sum > 0 {
				credits24 = sum
			}
		}
	}
	return credits24 + lastRound, nil
}

// Run keeps the fee thread right and refreshes hashrate and balance.
func (e *Engine) Run(stop <-chan struct{}) {
	tick := 0
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			tick++
			e.manageFee()
			if tick%2 == 0 {
				e.refreshStats()
			}
			// refreshBalance throttles itself to every 15 minutes; asking it more
			// often means a new wallet shows its mined amount right away.
			if tick%30 == 0 {
				e.refreshBalance()
			}
		}
	}
}

func (e *Engine) refreshStats() {
	e.mu.Lock()
	busy := e.statsBusy
	e.statsBusy = true
	e.mu.Unlock()
	if busy {
		return
	}
	go func() {
		s, err := fetchSummary(MainAPIPort)
		e.mu.Lock()
		defer e.mu.Unlock()
		e.statsBusy = false
		if err != nil || s == nil {
			return
		}
		for i := 0; i < 3 && i < len(s.Hashrate.Total); i++ {
			e.hash[i] = s.Hashrate.Total[i]
		}
		e.good = s.Results.SharesGood
		e.all = s.Results.SharesTotal
		e.ping = s.Connection.Ping
		e.statsAt = time.Now()
	}()
}

func (e *Engine) refreshBalance() {
	e.mu.Lock()
	// 每 30 分钟统计一次
	limit := 30 * time.Minute
	if time.Since(e.balanceAt) < limit {
		e.mu.Unlock()
		return
	}
	wallet := e.settings.Wallet
	pool := e.settings.Pool
	e.balanceAt = time.Now()
	e.mu.Unlock()

	go func() {
		b, err := fetchPoolBalance(wallet, pool)
		if err != nil {
			return
		}
		e.mu.Lock()
		if e.settings.Wallet == wallet && e.settings.Pool == pool {
			e.balance = b
		}
		e.mu.Unlock()
	}()
}

func payThreshold(pool string) float64 {
	if pool == "suprnova" {
		return PayThresholdSuprnova
	}
	return PayThreshold
}

// UIState is what the window polls twice a second.
type UIState struct {
	Version    string  `json:"version"`
	Paused     bool    `json:"paused"`
	Mining     bool    `json:"mining"`
	FeeRunning bool    `json:"feeRunning"`
	MinerFound bool    `json:"minerFound"`
	MinerPath  string  `json:"minerPath"`
	Wallet     string  `json:"wallet"`
	IsDefault  bool    `json:"isDefaultWallet"`
	Threads    int     `json:"threads"`
	Mode       string  `json:"mode"`
	Pool       string  `json:"pool"`
	Lang       string  `json:"lang"`
	Hash10     float64 `json:"hash10"`
	Hash60     float64 `json:"hash60"`
	Hash900    float64 `json:"hash900"`
	SharesGood float64 `json:"sharesGood"`
	SharesAll  float64 `json:"sharesTotal"`
	Ping       int     `json:"ping"`
	UptimeMin  int     `json:"uptimeMin"`
	Balance    float64 `json:"balance"`
	PayTo      float64 `json:"payTo"`
	Cores      int     `json:"cores"`
	Error      string  `json:"error"`
	FeeThreads int     `json:"feeThreads"`
}

func (e *Engine) State() UIState {
	e.mu.Lock()
	defer e.mu.Unlock()
	mining := e.mainProc != nil
	if e.settings.Mode == "solo" && !e.paused {
		mining = true
	}
	up := 0
	if mining && !e.startedAt.IsZero() {
		up = int(time.Since(e.startedAt).Minutes())
	}
	running, _ := e.feeStateLocked()
	pool := e.settings.Pool
	if pool != "official" {
		pool = "suprnova"
	}
	return UIState{
		Version:    AppVersion,
		Paused:     e.paused,
		Mining:     mining,
		FeeRunning: running,
		MinerFound: e.minerPath != "",
		MinerPath:  e.minerPath,
		Wallet:     e.settings.Wallet,
		IsDefault:  e.settings.Wallet == DefaultWallet,
		Threads:    e.settings.Threads,
		Mode:       e.settings.Mode,
		Pool:       pool,
		Lang:       e.settings.Lang,
		Hash10:     e.hash[0],
		Hash60:     e.hash[1],
		Hash900:    e.hash[2],
		SharesGood: e.good,
		SharesAll:  e.all,
		Ping:       e.ping,
		UptimeMin:  up,
		Balance:    e.balance,
		PayTo:      payThreshold(pool),
		Cores:      runtime.NumCPU(),
		Error:      e.lastErr,
		FeeThreads: FeeThreads,
	}
}
