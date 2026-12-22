//go:build windows

package platform

import (
	"os/exec"
	"syscall"
)

// detachedProcess is DETACHED_PROCESS, which syscall doesn't export.
const detachedProcess = 0x00000008

// detach starts cmd without Sourdot's console and in its own process
// group. A process attached to a console is killed when that console
// window closes, and console Ctrl-C/Ctrl-Break events go to the whole
// group, so without this a Sourdot started from a terminal would take the
// editor down with it.
//
// NOTE: not yet verified on real Windows hardware (see launch_windows.go).
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | detachedProcess,
	}
}
