package game

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A real window of this test's own, never shown, takes the picture and
// the keys as the game's does.
func TestDesktopWindow(t *testing.T) {
	keys := make(chan uintptr, 32)
	h, closeIt := openWindow(t, keys)
	defer closeIt()
	w := desktopWindow{h: h, pid: int(windows.GetCurrentProcessId())}
	if w.PID() == 0 || w.Front() || w.Minimised() {
		t.Errorf("pid %d, front %v, minimised %v", w.PID(), w.Front(), w.Minimised())
	}
	img, err := w.Picture()
	if err != nil || img.Rect.Dx() < 50 || img.Rect.Dy() < 50 {
		t.Fatalf("picture: %v", err)
	}
	if err := w.Type("/a"); err != nil {
		t.Fatal(err)
	}
	if err := w.ConsoleKey(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []uintptr{wmChar, wmChar, wmKeyDown, wmKeyUp, wmKeyDown, wmKeyUp} {
		select {
		case got := <-keys:
			if got != want {
				t.Errorf("message %#x, want %#x", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("no message %#x", want)
		}
	}
	gone := desktopWindow{h: 1}
	if _, err := gone.Picture(); err == nil {
		t.Error("a window that is gone gave a picture")
	}
	if gone.Type("a") == nil || gone.ConsoleKey() == nil {
		t.Error("a window that is gone took a key")
	}
}

type wndClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background windows.Handle
	MenuName, ClassName                *uint16
	IconSm                             windows.Handle
}

// openWindow opens a window that takes no focus, and sends the keyboard
// messages it gets to keys.
func openWindow(t *testing.T, keys chan<- uintptr) (windows.HWND, func()) {
	t.Helper()
	def := user32.NewProc("DefWindowProcW")
	opened, done := make(chan windows.HWND), make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(done)
		name, _ := windows.UTF16PtrFromString("t7kbTestGame")
		class := wndClass{ClassName: name, Background: 6, WndProc: windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
			if msg == wmKeyDown || msg == wmKeyUp || msg == wmChar {
				keys <- msg
				return 0
			}
			r, _, _ := def.Call(h, msg, wp, lp)
			return r
		})}
		class.Size = uint32(unsafe.Sizeof(class))
		_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
		const popup, toolWindow, noActivate = 0x80000000, 0x80, 0x08000000
		h, _, _ := user32.NewProc("CreateWindowExW").Call(toolWindow|noActivate, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)),
			popup, 0, 0, 80, 60, 0, 0, 0, 0)
		opened <- windows.HWND(h)
		if h == 0 {
			return
		}
		var msg [64]byte
		for {
			if r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); int32(r) <= 0 {
				return
			}
			_, _, _ = user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
	h := <-opened
	if h == 0 {
		t.Skip("no desktop to open a window on")
	}
	return h, func() {
		thread, _ := windows.GetWindowThreadProcessId(h, nil)
		_, _, _ = user32.NewProc("PostThreadMessageW").Call(uintptr(thread), 0x12, 0, 0) // WM_QUIT
		<-done
	}
}
