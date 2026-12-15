package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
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

func init() {
	children["start one"] = func(string) {
		_, _ = os.Stdin.Read(make([]byte, 1)) // until the test has put it in its job
		_ = os.Setenv("T7KB_CHILD", "stay")
		_, _ = StartDetached(os.Args[0])
		time.Sleep(time.Minute)
	}
	children["stay"] = func(file string) {
		writePID(file)
		time.Sleep(time.Minute)
	}
}

// An MCP server's host can run it in a job that ends every process in it when
// the host exits: what StartDetached starts outlives it, unless the job forbids
// leaving it, and starts all the same then.
func TestADetachedProcessOutlivesItsJob(t *testing.T) {
	for name, c := range map[string]struct {
		limits uint32
		stays  bool
	}{
		"a job that lets it leave": {windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK, true},
		"a job that forbids it":    {0, false},
	} {
		file := filepath.Join(t.TempDir(), "pid")
		host := exec.Command(os.Args[0])
		host.Env = append(os.Environ(), "T7KB_CHILD=start one", "T7KB_FILE="+file)
		in, err := host.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := host.Start(); err != nil {
			t.Fatal(err)
		}
		job := jobOf(t, host.Process.Pid, c.limits|windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE)
		_ = in.Close()
		pid := pidIn(t, file)
		h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
		if err != nil {
			t.Fatal(err)
		}
		_ = windows.CloseHandle(job)
		_ = host.Wait()
		ev, _ := windows.WaitForSingleObject(h, 1000)
		if stays := ev == uint32(windows.WAIT_TIMEOUT); stays != c.stays {
			t.Errorf("%s: it stays %v, want %v", name, stays, c.stays)
		}
		_ = windows.TerminateProcess(h, 0)
		_ = windows.CloseHandle(h)
	}
}

// jobOf puts the process pid in a job of its own with those limits.
func jobOf(t *testing.T, pid int, limits uint32) windows.Handle {
	t.Helper()
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = limits
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		t.Fatal(err)
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if err := windows.AssignProcessToJobObject(job, h); err != nil {
		t.Fatal(err)
	}
	return job
}
