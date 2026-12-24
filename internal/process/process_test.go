package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestAliveTellsARunningProcessFromAnEndedOne(t *testing.T) {
	c := exec.Command(os.Args[0], "-test.run=^$") // this test binary, running no test
	Detach(c)
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	if now := time.Now(); !Alive(os.Getpid(), now) || Alive(0, now) || Alive(c.Process.Pid, now) {
		t.Errorf("this process runs, pid 0 is none, an ended one runs no more")
	}
}

// Only Windows has a list to read: elsewhere nothing is found, and nothing is
// said to run.
func TestAProcessIsFoundByItsExecutable(t *testing.T) {
	exe := filepath.Base(os.Args[0])
	pids := PIDs(exe)
	if slices.Contains(pids, os.Getpid()) != listed || Runs(exe) != listed {
		t.Errorf("%s: %v, want this process, %d: %v", exe, pids, os.Getpid(), listed)
	}
	if Runs("t7kb_no_such_program.exe") || PIDs("t7kb_no_such_program.exe") != nil {
		t.Error("a program that doesn't run was found")
	}
}
