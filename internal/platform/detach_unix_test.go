//go:build unix

package platform

import (
	"os/exec"
	"syscall"
	"testing"
)

// A launched editor must not share Sourdot's process group, or a signal
// aimed at that group (dev.sh's `kill 0`, terminal Ctrl-C or SIGHUP) kills
// the editor too. Setsid makes the child lead a new session, and with it a
// new process group whose id is the child's own pid.
func TestStartDetachesFromProcessGroup(t *testing.T) {
	ed, err := start(exec.Command("sleep", "30"))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() {
		_ = ed.Process.Kill()
		<-ed.Exited
	})

	pid := ed.Process.Pid
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		t.Fatalf("getpgid: %v", err)
	}
	if pgid == syscall.Getpgrp() {
		t.Fatalf("editor shares our process group %d", pgid)
	}
	if pgid != pid {
		t.Fatalf("editor pgid = %d, want it to lead its own group (%d)", pgid, pid)
	}
}
