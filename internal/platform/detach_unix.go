//go:build unix

package platform

import (
	"os/exec"
	"syscall"
)

// detach starts cmd in a new session, so it shares neither Sourdot's
// process group nor its controlling terminal. Without this the editor
// receives every signal aimed at Sourdot's group: dev.sh's `kill 0` on
// exit, Ctrl-C in the terminal Sourdot was run from, and SIGHUP when that
// terminal closes -- so closing Sourdot took the editor down with it.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
