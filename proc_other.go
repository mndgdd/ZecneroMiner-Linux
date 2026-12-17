//go:build !linux

package main

import "os/exec"

// Only used to run the UI on a development machine (the miner itself is a Linux
// binary). The shipped program is linux-only.
func setProcAttr(cmd *exec.Cmd) {
	if cmd.Stdout == nil {
		cmd.Stdout = devNull()
	}
	if cmd.Stderr == nil {
		cmd.Stderr = devNull()
	}
}

func killTree(c *exec.Cmd) {
	if c == nil || c.Process == nil {
		return
	}
	_ = c.Process.Kill()
}
