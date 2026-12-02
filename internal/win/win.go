// Package win wraps the Win32 calls Bitquarium needs that golang.org/x/sys/windows doesn't.
package win

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pGetLastInputInfo    = user32.NewProc("GetLastInputInfo")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pRegisterHotKey      = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey    = user32.NewProc("UnregisterHotKey")
	pGetMessage          = user32.NewProc("GetMessageW")
	pPostThreadMessage   = user32.NewProc("PostThreadMessageW")
	pFindWindow          = user32.NewProc("FindWindowW")
	pSetForeground       = user32.NewProc("SetForegroundWindow")
	pAllowForeground     = user32.NewProc("AllowSetForegroundWindow")
	pMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	pEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	pQueryNotification   = shell32.NewProc("SHQueryUserNotificationState")
	pGetTickCount        = kernel32.NewProc("GetTickCount")
	pSetExecutionState   = kernel32.NewProc("SetThreadExecutionState")
)

// --- idle and "is the user busy" ---

// Idle returns how long since the last keyboard or mouse input, and that input's time stamp.
func Idle() (time.Duration, uint32) {
	info := struct{ size, time uint32 }{size: 8}
	pGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	now, _, _ := pGetTickCount.Call()
	return time.Duration(uint32(now)-info.time) * time.Millisecond, info.time // uint32 math survives the 49-day wrap
}

// SHQueryUserNotificationState answers.
const (
	QunsNotPresent           = 1 // locked, screen saver, or another user's session
	QunsBusy                 = 2 // a fullscreen app
	QunsRunningD3DFullScreen = 3 // a fullscreen game
	QunsPresentationMode     = 4
	QunsAcceptsNotifications = 5 // normal desktop
	QunsQuietTime            = 6
	QunsApp                  = 7 // a fullscreen Store app
)

func NotificationState() int {
	var st int32
	if hr, _, _ := pQueryNotification.Call(uintptr(unsafe.Pointer(&st))); hr != 0 {
		return 0
	}
	return int(st)
}

// --- monitors ---

type Rect struct{ Left, Top, Right, Bottom int32 }

func MonitorCount() int {
	const smCMonitors = 80
	n, _, _ := pGetSystemMetrics.Call(smCMonitors)
	return int(n)
}

var (
	enumMu   sync.Mutex
	enumOut  []Rect
	enumProc = windows.NewCallback(func(_, _ uintptr, r *Rect, _ uintptr) uintptr {
		enumOut = append(enumOut, *r)
		return 1
	})
)

// Monitors returns every monitor's desktop rect in physical pixels (the caller must be DPI aware).
func Monitors() []Rect {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = nil
	pEnumDisplayMonitors.Call(0, 0, enumProc, 0)
	return enumOut
}

// WindowMonitor returns the rect of the monitor showing the top-level window titled title.
func WindowMonitor(title string) (Rect, bool) {
	t, _ := windows.UTF16PtrFromString(title)
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
	if h == 0 {
		return Rect{}, false
	}
	const defaultToNearest = 2
	m, _, _ := pMonitorFromWindow.Call(h, defaultToNearest)
	info := struct {
		size        uint32
		monitor, wk Rect
		flags       uint32
	}{size: 40}
	ok, _, _ := pGetMonitorInfo.Call(m, uintptr(unsafe.Pointer(&info)))
	return info.monitor, ok != 0
}

// Focus brings the window titled title to the front, if Windows allows it.
func Focus(title string) {
	t, _ := windows.UTF16PtrFromString(title)
	if h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(t))); h != 0 {
		pSetForeground.Call(h)
	}
}

// LetChildrenFocus passes this process's right to take the foreground on to
// the processes it starts next (it only has that right just after a click).
func LetChildrenFocus() {
	const asfwAny = ^uintptr(0)
	pAllowForeground.Call(asfwAny)
}

// AllowDisplaySleep clears this thread's "display required" flag. GLFW sets it for
// fullscreen windows, which would stop the monitor from ever turning off.
func AllowDisplaySleep() {
	const esContinuous = 0x80000000
	pSetExecutionState.Call(esContinuous)
}

// --- Esc anywhere ---

// OnEscape calls fn whenever Esc is pressed, whichever window has focus, until stop is called.
// A pane started while the PC was idle may not get keyboard focus, so Esc can't rely on it.
// ok is false when another app already owns Esc as a hotkey.
func OnEscape(fn func()) (stop func(), ok bool) {
	const (
		modNoRepeat = 0x4000
		vkEscape    = 0x1B
		wmHotkey    = 0x0312
		wmQuit      = 0x0012
	)
	type started struct {
		tid uint32
		ok  bool
	}
	ch := make(chan started)
	go func() {
		runtime.LockOSThread() // the hotkey's messages go to the thread that registered it
		r, _, _ := pRegisterHotKey.Call(0, 1, modNoRepeat, vkEscape)
		ch <- started{windows.GetCurrentThreadId(), r != 0}
		if r == 0 {
			return
		}
		defer pUnregisterHotKey.Call(0, 1)
		var m struct {
			hwnd     uintptr
			message  uint32
			wParam   uintptr
			lParam   uintptr
			time     uint32
			ptX, ptY int32
			lPrivate uint32
		}
		for {
			if r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
				return
			}
			if m.message == wmHotkey {
				fn()
			}
		}
	}()
	s := <-ch
	if !s.ok {
		return func() {}, false
	}
	var once sync.Once
	return func() { once.Do(func() { pPostThreadMessage.Call(uintptr(s.tid), wmQuit, 0, 0) }) }, true
}

// --- one tray at a time ---

var openEvent, _ = windows.UTF16PtrFromString(`Local\BitquariumOpen`)

// FirstInstance reports whether no other tray is running. The mutex lives as
// long as the process. When another tray owns it, the handle is closed again,
// or holding it would keep the mutex alive after that tray exits.
func FirstInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\Bitquarium`)
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		windows.CloseHandle(h)
		return false
	}
	return true
}

// SignalOpen asks the running tray to open the aquarium.
func SignalOpen() error {
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, openEvent)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}

// OnOpenSignal calls fn each time another launch calls SignalOpen.
func OnOpenSignal(fn func()) error {
	h, err := windows.CreateEvent(nil, 0, 0, openEvent)
	if err != nil {
		return err
	}
	go func() {
		for {
			if ev, _ := windows.WaitForSingleObject(h, windows.INFINITE); ev != windows.WAIT_OBJECT_0 {
				return
			}
			fn()
		}
	}()
	return nil
}

// --- panes die with the tray ---

// KillOnCloseJob returns a job whose processes are killed when its last handle
// closes, which happens when the tray exits or crashes.
func KillOnCloseJob() (windows.Handle, error) {
	j, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(j, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	return j, err
}

func AddToJob(job windows.Handle, pid int) error {
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.AssignProcessToJobObject(job, h)
}

// --- start with Windows ---

const runKey, runValue = `Software\Microsoft\Windows\CurrentVersion\Run`, "Bitquarium"

func Autostart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func SetAutostart(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(runValue, `"`+exe+`"`)
}
