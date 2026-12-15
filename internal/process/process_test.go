package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// Run as a child, this binary does what T7KB_CHILD says, given T7KB_FILE.
func TestMain(m *testing.M) {
	if f, ok := children[os.Getenv("T7KB_CHILD")]; ok {
		f(os.Getenv("T7KB_FILE"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

var children = map[string]func(file string){"write its pid": writePID}

func writePID(file string) {
	_ = os.WriteFile(file+".part", []byte(strconv.Itoa(os.Getpid())), 0o644)
	_ = os.Rename(file+".part", file)
}

// pidIn waits for the pid a child writes in file.
func pidIn(t *testing.T, file string) int {
	t.Helper()
	for range 200 {
		if b, err := os.ReadFile(file); err == nil {
			pid, _ := strconv.Atoi(string(b))
			return pid
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the child never ran")
	return 0
}

func TestStartDetachedRunsTheProgram(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pid")
	t.Setenv("T7KB_CHILD", "write its pid")
	t.Setenv("T7KB_FILE", file)
	pid, err := StartDetached(os.Args[0])
	if err != nil || pid <= 0 || pidIn(t, file) != pid {
		t.Errorf("pid %d, %v", pid, err)
	}
	if _, err := StartDetached(filepath.Join(t.TempDir(), "none.exe")); err == nil {
		t.Error("a program that isn't there started")
	}
}

func TestAliveTellsARunningProcessFromAnEndedOne(t *testing.T) {
	c := exec.Command(os.Args[0], "-test.run=^$") // this test binary, running no test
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
