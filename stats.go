package main

import (
	"encoding/json"
	"io"
	"net/http"
	"runtime"
	"strconv"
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
func fetchPoolBalance(wallet string) (float64, error) {
	if len(wallet) < 60 {
		return 0, nil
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
			// refreshBalance throttles itself to every 25 minutes; asking it more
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
	if time.Since(e.balanceAt) < 25*time.Minute {
		e.mu.Unlock()
		return
	}
	wallet := e.settings.Wallet
	e.balanceAt = time.Now()
	e.mu.Unlock()

	go func() {
		b, err := fetchPoolBalance(wallet)
		if err != nil {
			return
		}
		e.mu.Lock()
		if e.settings.Wallet == wallet {
			e.balance = b
		}
		e.mu.Unlock()
	}()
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
		Lang:       e.settings.Lang,
		Hash10:     e.hash[0],
		Hash60:     e.hash[1],
		Hash900:    e.hash[2],
		SharesGood: e.good,
		SharesAll:  e.all,
		Ping:       e.ping,
		UptimeMin:  up,
		Balance:    e.balance,
		PayTo:      PayThreshold,
		Cores:      runtime.NumCPU(),
		Error:      e.lastErr,
		FeeThreads: FeeThreads,
	}
}
