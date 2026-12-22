package platform

import (
	"os"
	"os/exec"
)

// Editor is a process started by Launch. The editor runs detached from
// Sourdot (see detach) and outlives it, but while Sourdot is running it's
// still the parent, so Launch waits on it in the background: without that,
// every editor the user closes stays behind as a zombie until Sourdot
// itself exits. Once Sourdot exits, the editor is reparented and reaped by
// the system as usual.
//
// Exited receives the process's exit status once, when it ends. Callers
// that don't track the editor can ignore it -- it's buffered, so the
// reaping goroutine never blocks.
type Editor struct {
	Process *os.Process
	Exited  <-chan error
}

func start(cmd *exec.Cmd) (*Editor, error) {
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	return &Editor{Process: cmd.Process, Exited: exited}, nil
}
