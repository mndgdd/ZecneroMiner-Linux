//go:build linux

package main

import (
	"os/exec"
	"syscall"
)

// setProcAttr puts the miner in its own process group, so a kill takes the whole
// tree down and Ctrl-C in the terminal only hits this program.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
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
	pid := c.Process.Pid
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	_ = syscall.Kill(-pid, syscall.SIGKILL)
}
