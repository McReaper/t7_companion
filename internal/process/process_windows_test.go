package process

import (
	"os"
	"strings"
	"testing"
	"time"
)

const listed = true

// After a restart of Windows a pid kept from before can be another program's:
// that one started later than whoever kept it could have.
func TestAliveTellsAReusedPid(t *testing.T) {
	now := time.Now()
	if !Alive(os.Getpid(), now) || Alive(os.Getpid(), now.Add(-24*time.Hour)) {
		t.Error("this process runs, and didn't yesterday")
	}
}

func TestAProcessNamesTheOneThatStartedIt(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Of(strings.ToUpper(exe[strings.LastIndexByte(exe, '\\')+1:])) { // Windows tells no case apart
		if p == (Process{os.Getpid(), os.Getppid()}) {
			return
		}
	}
	t.Errorf("this process, %d started by %d, isn't listed", os.Getpid(), os.Getppid())
}

func TestAHandleThatIsntOpenHasNoStart(t *testing.T) {
	if at, ok := StartOf(0); ok || !at.IsZero() {
		t.Errorf("%s %v", at, ok)
	}
}
