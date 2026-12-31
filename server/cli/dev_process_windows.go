//go:build windows

package cli

import "os/exec"

func prepareProcessGroup(cmd *exec.Cmd) {}

func signalProcessGroup(cmd *exec.Cmd, force bool) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}
