package desktop

import (
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"runtime"
	"time"
	"unsafe"
	"voidfissures/internal/tracker"
)

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	shellNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	wts         = windows.NewLazySystemDLL("wtsapi32.dll")
	defProc     = user32.NewProc("DefWindowProcW")
	post        = user32.NewProc("PostMessageW")
)

const (
	trayClass           = "VoidFissures.Tray"
	trayCallback        = 0x8001
	showExisting        = 0x8002
	wmTimer             = 0x113
	retryTimer          = 1
	wmClose             = 0x10
	wmDestroy           = 2
	leftUp              = 0x202
	rightUp             = 0x205
	openWindow          = 1
	toggleStartup       = 2
	exitApp             = 3
	openMenu            = 4
	restoreIcon         = 5
	toggleTopmost       = 6
	toggleNotifications = 7
)

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classBytes, windowBytes            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}
type message struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}
type iconData struct {
	size                uint32
	window              uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloon             uintptr
}
type tray struct {
	window, dashboard   uintptr
	icon                iconData
	created             uint32
	exe                 string
	controller          *tracker.Controller
	open, quit          func()
	done                chan struct{}
	maintain            func()
	hasIcon, subscribed bool
	missing             int
	failure             error
}

func singleInstance(name string, hidden bool, show func() bool) (windows.Handle, error) {
	key := windows.StringToUTF16Ptr(name)
	deadline := time.Now().Add(10 * time.Second)
	for {
		h, err := windows.CreateMutex(nil, false, key)
		if err != windows.ERROR_ALREADY_EXISTS {
			return h, err
		}
		windows.CloseHandle(h)
		if hidden || show() {
			return 0, nil
		}
		if time.Now().After(deadline) {
			return 0, fmt.Errorf("Void Fissures is already running but hasn't finished starting")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
func showRunning() bool {
	h, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(trayClass))), 0)
	if h == 0 {
		return false
	}
	ok, _, _ := post.Call(h, showExisting, 0, 0)
	return ok != 0
}
func trayCommand(created, msg uint32, lParam uintptr) int {
	if msg == showExisting {
		return openWindow
	}
	if created != 0 && created == msg {
		return restoreIcon
	}
	if msg == trayCallback {
		switch lParam {
		case leftUp:
			return openWindow
		case rightUp:
			return openMenu
		}
	}
	return 0
}
func trayIcon(instance uintptr) uintptr {
	const appIconID = 1
	const imageIcon = 1
	h, _, _ := user32.NewProc("LoadImageW").Call(instance, appIconID, imageIcon, 32, 32, 0)
	return h
}
func (t *tray) addIcon() bool {
	ok, _, _ := shellNotify.Call(0, uintptr(unsafe.Pointer(&t.icon)))
	if ok == 0 {
		ok, _, _ = shellNotify.Call(1, uintptr(unsafe.Pointer(&t.icon)))
	}
	return ok != 0
}
func (t *tray) registrationFailed() bool {
	if t.hasIcon {
		t.missing = 0
		return false
	}
	t.missing++
	return t.missing >= 15
}
func (t *tray) ensureRegistered() {
	if !t.hasIcon {
		t.hasIcon = t.addIcon()
	}
	if !t.subscribed {
		ok, _, _ := wts.NewProc("WTSRegisterSessionNotification").Call(t.window, 0)
		t.subscribed = ok != 0
	}
	if t.registrationFailed() {
		user32.NewProc("KillTimer").Call(t.window, retryTimer)
		t.failure = fmt.Errorf("Windows could not add the tray icon. Tracking stopped. Restart Void Fissures when Explorer is available.")
		go t.quit()
		return
	}
	if t.hasIcon && t.subscribed {
		user32.NewProc("KillTimer").Call(t.window, retryTimer)
	} else {
		ok, _, _ := user32.NewProc("SetTimer").Call(t.window, retryTimer, 2000, 0)
		if ok == 0 && !t.hasIcon {
			t.failure = fmt.Errorf("Windows could not restore the tray icon. Tracking stopped.")
			go t.quit()
		}
	}
}
func (t *tray) createMenu(startup bool) uintptr {
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return 0
	}
	add := func(id uintptr, label string, checked bool) {
		flags := uintptr(0)
		if checked {
			flags = 8
		}
		user32.NewProc("AppendMenuW").Call(menu, flags, id, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(label))))
	}
	add(openWindow, "Open", false)
	add(toggleNotifications, "Notifications", t.controller.View().NotificationsEnabled)
	add(toggleTopmost, "Always on top", isTopmost(t.dashboard))
	add(toggleStartup, "Start with Windows", startup)
	add(exitApp, "Quit", false)
	return menu
}
func (t *tray) menu() {
	startup := startsAtLogin(t.exe)
	menu := t.createMenu(startup)
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	var pt struct{ x, y int32 }
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	user32.NewProc("SetForegroundWindow").Call(t.window)
	cmd, _, _ := user32.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(pt.x), uintptr(pt.y), 0, t.window, 0)
	post.Call(t.window, 0, 0, 0)
	t.menuCommand(cmd, startup)
}
func (t *tray) menuCommand(cmd uintptr, startup bool) {
	switch cmd {
	case openWindow:
		go t.open()
	case toggleNotifications:
		post.Call(t.dashboard, toggleDashboardNotifications, 0, 0)
	case toggleTopmost:
		post.Call(t.dashboard, toggleDashboardTopmost, 0, 0)
	case toggleStartup:
		if err := setStartup(t.exe, !startup); err != nil {
			windows.MessageBox(windows.HWND(t.window), windows.StringToUTF16Ptr(err.Error()), windows.StringToUTF16Ptr("Start with Windows"), windows.MB_OK|windows.MB_ICONERROR)
		}
	case exitApp:
		go t.quit()
	}
}
func (t *tray) handle(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if signal, ok := powerSignal(msg, wParam); ok {
		t.controller.Power(signal)
		return 1
	}
	if msg == wmDestroy {
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	if msg == wmTimer && wParam == retryTimer {
		t.maintain()
		return 0
	}
	switch trayCommand(t.created, msg, lParam) {
	case openWindow:
		go t.open()
	case openMenu:
		t.menu()
	case restoreIcon:
		t.hasIcon = false
		t.maintain()
	default:
		ret, _, _ := defProc.Call(hwnd, uintptr(msg), wParam, lParam)
		return ret
	}
	return 0
}
func (t *tray) create() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	t.exe = exe
	var module windows.Handle
	if err = windows.GetModuleHandleEx(2, nil, &module); err != nil {
		return err
	}
	name := windows.StringToUTF16Ptr(trayClass)
	wc := windowClass{instance: uintptr(module), proc: windows.NewCallback(t.handle), name: name}
	wc.size = uint32(unsafe.Sizeof(wc))
	ok, _, err := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if ok == 0 {
		return fmt.Errorf("register tray class: %w", err)
	}
	t.window, _, err = user32.NewProc("CreateWindowExW").Call(0x80, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 0, 0, 0, 0, uintptr(module), 0)
	if t.window == 0 {
		return fmt.Errorf("create tray: %w", err)
	}
	created, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	t.created = uint32(created)
	t.icon = iconData{window: t.window, id: 1, callback: trayCallback, flags: 7, icon: trayIcon(uintptr(module))}
	t.icon.size = uint32(unsafe.Sizeof(t.icon))
	copy(t.icon.tip[:], windows.StringToUTF16("Void Fissures"))
	if t.icon.icon == 0 {
		return fmt.Errorf("unable to add Void Fissures to the Windows tray")
	}
	t.maintain = t.ensureRegistered
	t.maintain()
	return nil
}
func (t *tray) run(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.done)
	err := t.create()
	ready <- err
	if err != nil {
		return
	}
	defer user32.NewProc("DestroyIcon").Call(t.icon.icon)
	defer shellNotify.Call(2, uintptr(unsafe.Pointer(&t.icon)))
	defer wts.NewProc("WTSUnRegisterSessionNotification").Call(t.window)
	get := user32.NewProc("GetMessageW")
	dispatch := user32.NewProc("DispatchMessageW")
	for {
		var msg message
		result, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 {
			return
		}
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func (t *tray) close() {
	post.Call(t.window, wmClose, 0, 0)
	<-t.done
}
