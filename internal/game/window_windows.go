package game

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/McReaper/t7_companion/internal/level/picture"
	"github.com/McReaper/t7_companion/internal/process"
)

const (
	gameExe     = "BlackOps3.exe"
	windowClass = "CoDBlackOps"

	wmKeyDown, wmKeyUp, wmChar = 0x0100, 0x0101, 0x0102

	vkReturn        = 0x0D
	scanReturn      = 0x1C
	scanConsole     = 0x29 // the key above Tab, whatever the layout prints on it
	mapScanToVK     = 1
	smtoAbortIfHung = 0x0002
	messageMS       = 2000

	pwClientOnly, pwRenderFullContent = 1, 2
	perMonitorAwareV2                 = ^uintptr(3) // -4
	biRGB, dibRGBColors               = 0, 0
)

var (
	user32, gdi32                   = windows.NewLazySystemDLL("user32.dll"), windows.NewLazySystemDLL("gdi32.dll")
	pFindWindowEx                   = user32.NewProc("FindWindowExW")
	pSendMessageTimeout             = user32.NewProc("SendMessageTimeoutW")
	pMapVirtualKey                  = user32.NewProc("MapVirtualKeyW")
	pIsIconic                       = user32.NewProc("IsIconic")
	pGetClientRect                  = user32.NewProc("GetClientRect")
	pPrintWindow                    = user32.NewProc("PrintWindow")
	pGetDC, pReleaseDC              = user32.NewProc("GetDC"), user32.NewProc("ReleaseDC")
	pSetThreadDpi                   = user32.NewProc("SetThreadDpiAwarenessContext")
	pCreateCompatibleDC             = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection               = gdi32.NewProc("CreateDIBSection")
	pSelectObject                   = gdi32.NewProc("SelectObject")
	pDeleteObject, pDeleteDC        = gdi32.NewProc("DeleteObject"), gdi32.NewProc("DeleteDC")
	errNoAnswer                     = errors.New("the game's window doesn't answer: it is loading, or hung")
	_                        Window = desktopWindow{}
)

type desktopWindow struct {
	h   windows.HWND
	pid int
}

// Find is the open game's window; without one, the pid of a game that runs all
// the same, 0 for none.
func Find() (Window, int) {
	pids := process.PIDs(gameExe)
	if len(pids) == 0 {
		return nil, 0
	}
	class, _ := windows.UTF16PtrFromString(windowClass)
	var h uintptr
	for {
		if h, _, _ = pFindWindowEx.Call(0, h, uintptr(unsafe.Pointer(class)), 0); h == 0 {
			return nil, pids[0]
		}
		var owner uint32
		if _, err := windows.GetWindowThreadProcessId(windows.HWND(h), &owner); err != nil || !windows.IsWindowVisible(windows.HWND(h)) {
			continue
		}
		for _, pid := range pids {
			if int(owner) == pid {
				return desktopWindow{windows.HWND(h), pid}, pid
			}
		}
	}
}

func (w desktopWindow) PID() int    { return w.pid }
func (w desktopWindow) Front() bool { return windows.GetForegroundWindow() == w.h }
func (w desktopWindow) Minimised() bool {
	r, _, _ := pIsIconic.Call(uintptr(w.h))
	return r != 0
}

func (w desktopWindow) send(msg uint32, wparam, lparam uintptr) error {
	var got uintptr
	if r, _, _ := pSendMessageTimeout.Call(uintptr(w.h), uintptr(msg), wparam, lparam, smtoAbortIfHung, messageMS, uintptr(unsafe.Pointer(&got))); r == 0 {
		return errNoAnswer
	}
	return nil
}

func (w desktopWindow) key(vk, scan uintptr) error {
	l := 1 | scan<<16
	if err := w.send(wmKeyDown, vk, l); err != nil {
		return err
	}
	return w.send(wmKeyUp, vk, l|3<<30)
}

func (w desktopWindow) ConsoleKey() error {
	vk, _, _ := pMapVirtualKey.Call(scanConsole, mapScanToVK)
	return w.key(vk, scanConsole)
}

func (w desktopWindow) Type(text string) error {
	for _, c := range windows.StringToUTF16(text) {
		if c == 0 {
			break
		}
		if err := w.send(wmChar, uintptr(c), 1); err != nil {
			return err
		}
	}
	return w.key(vkReturn, scanReturn)
}

type bitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	Used, Important        uint32
	_                      uint32 // the color table, unused at 32 bits
}

// Picture asks Windows for the window's own content. It never copies the
// screen, where another window's would be in it.
func (w desktopWindow) Picture() (*image.RGBA, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if pSetThreadDpi.Find() == nil { // true pixels on a scaled display
		if old, _, _ := pSetThreadDpi.Call(perMonitorAwareV2); old != 0 {
			defer func() { _, _, _ = pSetThreadDpi.Call(old) }()
		}
	}
	var r windows.Rect
	if ok, _, _ := pGetClientRect.Call(uintptr(w.h), uintptr(unsafe.Pointer(&r))); ok == 0 || r.Right <= 0 || r.Bottom <= 0 {
		return nil, errors.New("the game's window has closed, or has no size")
	}
	dc, _, _ := pGetDC.Call(uintptr(w.h))
	if dc == 0 {
		return nil, errors.New("the game's window gave no drawing context")
	}
	defer func() { _, _, _ = pReleaseDC.Call(uintptr(w.h), dc) }()
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	defer func() { _, _, _ = pDeleteDC.Call(mem) }()
	bi := bitmapInfo{Width: r.Right, Height: -r.Bottom, Planes: 1, Bits: 32, Compression: biRGB} // a negative height: top row first
	bi.Size = 40
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil, fmt.Errorf("no room for a %d×%d picture", r.Right, r.Bottom)
	}
	defer func() { _, _, _ = pDeleteObject.Call(bmp) }()
	old, _, _ := pSelectObject.Call(mem, bmp)
	defer func() { _, _, _ = pSelectObject.Call(mem, old) }()
	if ok, _, _ := pPrintWindow.Call(uintptr(w.h), mem, pwClientOnly|pwRenderFullContent); ok == 0 {
		return nil, errors.New("windows could not copy the game's window")
	}
	return picture.FromBGRA(unsafe.Slice((*byte)(bits), int(r.Right)*int(r.Bottom)*4), int(r.Right), int(r.Bottom))
}
