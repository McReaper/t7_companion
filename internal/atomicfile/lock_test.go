package atomicfile

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Run as a child, this binary takes the lock it is given and dies with it.
func TestMain(m *testing.M) {
	if path := os.Getenv("T7KB_DIE_LOCKED"); path != "" {
		if _, err := Lock(path); err != nil {
			os.Exit(1)
		}
		os.Exit(3)
	}
	os.Exit(m.Run())
}

func TestLockWaitsForItsHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.lock")
	unlock, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan error)
	go func() {
		again, err := Lock(path)
		if err == nil {
			again()
		}
		got <- err
	}()
	select {
	case <-got:
		t.Fatal("two hold the lock at once")
	case <-time.After(100 * time.Millisecond):
	}
	unlock()
	if err := <-got; err != nil {
		t.Errorf("once it is free: %v", err)
	}
}

func TestALockGoesWithItsProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.lock")
	c := exec.Command(os.Args[0])
	c.Env = append(os.Environ(), "T7KB_DIE_LOCKED="+path)
	if _ = c.Run(); c.ProcessState.ExitCode() != 3 {
		t.Fatalf("the child took no lock: %s", c.ProcessState)
	}
	unlock, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	if _, err := Lock(filepath.Join(path, "x")); err == nil {
		t.Error("a lock file that can't be made, and no error")
	}
}
