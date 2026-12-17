package main

import (
	"bytes"
	"os/exec"
)

// Solo mode is not reimplemented here: it needs the official node (zecnerod),
// the bridge and its own mining key, all of which the official install-miner.sh
// sets up and keeps upgraded. This program only switches it on and off.

func (e *Engine) startSoloLocked() {
	cli := officialCLI()
	if cli == "" {
		e.lastErr = "solo"
		e.logf("solo mode: official zecnero-miner not found (run install-miner.sh)")
		return
	}
	if out, err := runOfficial(cli, "mode", "solo"); err != nil {
		e.lastErr = "solo"
		e.logf("zecnero-miner mode solo failed: %v %s", err, out)
		return
	}
	out, err := runOfficial(cli, "start")
	if err != nil {
		e.lastErr = "solo"
		e.logf("zecnero-miner start failed: %v %s", err, out)
		return
	}
	e.lastErr = ""
	e.startedAt = nowFunc()
	e.logf("solo mining started through the official node (payout goes to the ~/zecnero mining key)")
}

func (e *Engine) stopSoloLocked() {
	cli := officialCLI()
	if cli == "" {
		return
	}
	if _, err := runOfficial(cli, "stop"); err == nil {
		e.logf("official zecnero-miner stopped")
	}
}

// SoloStatus returns the official CLI status output, or "" when unavailable.
func SoloStatus() string {
	cli := officialCLI()
	if cli == "" {
		return ""
	}
	out, err := runOfficial(cli, "status")
	if err != nil && out == "" {
		return ""
	}
	return out
}

func runOfficial(cli string, args ...string) (string, error) {
	cmd := exec.Command(cli, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	s := buf.String()
	if len(s) > 4000 {
		s = s[len(s)-4000:]
	}
	return s, err
}
