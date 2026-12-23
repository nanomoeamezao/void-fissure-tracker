package desktop

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"voidfissures/internal/settings"
)

const dashboardClass = "VoidFissures.Dashboard"
const (
	wsExTopmost       = 0x8
	minWidth          = 736
	minHeight         = 400
	wmSize            = 5
	wmPaint           = 15
	wmEraseBackground = 20
	wmMinMax          = 0x24
	wmKeyDown         = 0x100
	wmCommand         = 0x111
	wmEditColor       = 0x133
	wmMouseMove       = 0x200
	wmLeftDown        = 0x201
	wmWheel           = 0x20a
	wmCaptureChanged  = 0x215
	wmMouseLeave      = 0x2a3
	wmDPIChanged      = 0x2e0
)

type paintStruct struct {
	dc                   uintptr
	erase                int32
	area                 rect
	restore, incremental int32
	reserved             [32]byte
}
type point struct{ x, y int32 }
type minMax struct{ reserved, maxSize, maxPos, minTrack, maxTrack point }

func isTopmost(hwnd uintptr) bool {
	const gwlExStyle = ^uintptr(19)
	style, _, _ := user32.NewProc("GetWindowLongW").Call(hwnd, gwlExStyle)
	return style&wsExTopmost != 0
}

func monitorWorkArea(bounds rect) rect {
	monitor, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&bounds)), 2)
	var info struct {
		size          uint32
		monitor, work rect
		flags         uint32
	}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return rect{0, 0, 1280, 720}
	}
	return info.work
}

func (w *dashboard) setDPI(dpi int, work rect) {
	requested := (dpi*w.prefs.ScalePercent + 50) / 100
	fit := min(int(work.right-work.left)*96/minWidth, int(work.bottom-work.top)*96/minHeight)
	w.dpi = max(1, min(requested, fit))
}

func (w *dashboard) create(prefs *settings.Preferences) error {
	var module windows.Handle
	if err := windows.GetModuleHandleEx(2, nil, &module); err != nil {
		return err
	}
	w.prefs = prefs
	systemDPI := 96
	if getDPI := user32.NewProc("GetDpiForSystem"); getDPI.Find() == nil {
		dpi, _, _ := getDPI.Call()
		if dpi > 0 {
			systemDPI = int(dpi)
		}
	}
	cursor := user32.NewProc("LoadCursorW")
	w.arrow, _, _ = cursor.Call(0, 32512)
	w.hand, _, _ = cursor.Call(0, 32649)
	name := windows.StringToUTF16Ptr(dashboardClass)
	wc := windowClass{instance: uintptr(module), name: name, proc: windows.NewCallback(w.handle), cursor: w.arrow, style: 3}
	wc.size = uint32(unsafe.Sizeof(wc))
	atom, _, err := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("register dashboard: %w", err)
	}
	work := monitorWorkArea(rect{0, 0, 1, 1})
	w.setDPI(systemDPI, work)
	width, height := min(px(864, w.dpi), int(work.right-work.left)), min(px(590, w.dpi), int(work.bottom-work.top))
	x, y := (int(work.left+work.right)-width)/2, (int(work.top+work.bottom)-height)/2
	create := user32.NewProc("CreateWindowExW")
	title := windows.StringToUTF16Ptr("Void Fissures")
	style := uintptr(1)
	if prefs.AlwaysOnTop {
		style |= wsExTopmost
	}
	hwnd, _, err := create.Call(style, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), 0x02cf0000, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, uintptr(module), 0)
	if hwnd == 0 {
		return fmt.Errorf("create dashboard: %w", err)
	}
	w.hwnd = hwnd
	dark := int32(1)
	dwm := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	}
	edit, _, err := create.Call(0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("EDIT"))), 0, 0x40000080, 0, 0, 1, 1, hwnd, 10, uintptr(module), 0)
	if edit == 0 {
		w.destroy()
		return fmt.Errorf("create search: %w", err)
	}
	w.edit = edit
	w.editBrush, _, _ = gdi.NewProc("CreateSolidBrush").Call(rgb(0x0d141e))
	sendMessage.Call(edit, 0xc5, 256, 0)
	w.setFont()
	var r rect
	user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w.width, w.height = int(r.right), int(r.bottom)
	return nil
}
func (w *dashboard) setFont() {
	old := w.editFont
	w.editFont = fontFor(regular, w.dpi)
	sendMessage.Call(w.edit, 0x30, w.editFont, 1)
	if old != 0 {
		deleteObject.Call(old)
	}
	w.input = box{}
}
func (w *dashboard) destroy() {
	user32.NewProc("DestroyWindow").Call(w.hwnd)
	var module windows.Handle
	if windows.GetModuleHandleEx(2, nil, &module) == nil {
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(dashboardClass))), uintptr(module))
	}
	if w.editFont != 0 {
		deleteObject.Call(w.editFont)
	}
	if w.editBrush != 0 {
		deleteObject.Call(w.editBrush)
	}
}
func (w *dashboard) paint() {
	var ps paintStruct
	dc, _, _ := user32.NewProc("BeginPaint").Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer user32.NewProc("EndPaint").Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	if !w.shown || w.minimized || w.width <= 0 || w.height <= 0 || dc == 0 {
		return
	}
	c, err := newCanvas(w.width, w.height, w.dpi)
	if err != nil {
		return
	}
	defer c.close()
	c.draw(w.screen, w.frame, time.Now(), w.hover, w.focus)
	if w.filters && !w.editing {
		b := w.frame.search
		c.text(b.span(b.left+10, b.width()-20), "Find a mission, node or planet", regular, 0x94a3b8, left)
	}
	gdi.NewProc("BitBlt").Call(dc, 0, 0, uintptr(w.width), uintptr(w.height), c.dc, 0, 0, 0xcc0020)
}
func (w *dashboard) showSettingsError(err error) {
	if err != nil {
		w.view.SettingsError = err.Error()
		w.sync()
	}
}
func (w *dashboard) handle(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmMinMax:
		bounds := *(**minMax)(unsafe.Pointer(&lp))
		bounds.minTrack = point{int32(px(minWidth, w.dpi)), int32(px(minHeight, w.dpi))}
		return 0
	case wmDPIChanged:
		b := *(**rect)(unsafe.Pointer(&lp))
		work := monitorWorkArea(*b)
		w.setDPI(int(wp&0xffff), work)
		if w.edit != 0 {
			w.setFont()
		}
		width, height := min(b.right-b.left, work.right-work.left), min(b.bottom-b.top, work.bottom-work.top)
		user32.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(b.left), uintptr(b.top), uintptr(width), uintptr(height), 0x14)
		w.sync()
		return 0
	case wmSize:
		w.minimized = wp == 1
		if !w.minimized {
			w.width = int(lp & 0xffff)
			w.height = int((lp >> 16) & 0xffff)
			w.refresh(time.Now())
		}
		w.sync()
		return 0
	case wmClose:
		w.hide()
		return 0
	case showDashboard:
		w.open()
		return 0
	case toggleDashboardNotifications:
		w.showSettingsError(w.controller.ToggleNotifications())
		return 0
	case toggleDashboardTopmost:
		const hwndTopmost, hwndNotTopmost = ^uintptr(0), ^uintptr(1)
		const swpNoActivate, swpNoMove, swpNoSize = 0x10, 2, 1
		after := hwndTopmost
		if isTopmost(hwnd) {
			after = hwndNotTopmost
		}
		ok, _, err := user32.NewProc("SetWindowPos").Call(hwnd, after, 0, 0, 0, 0, swpNoActivate|swpNoMove|swpNoSize)
		if ok == 0 {
			windows.MessageBox(windows.HWND(hwnd), windows.StringToUTF16Ptr(err.Error()), windows.StringToUTF16Ptr("Always on top"), windows.MB_OK|windows.MB_ICONERROR)
			return 0
		}
		w.prefs.AlwaysOnTop = after == hwndTopmost
		w.showSettingsError(w.controller.Change(w.controller.View().Watch))
		return 0
	case viewChanged:
		if w.shown {
			w.update(w.controller.View())
			w.sync()
		}
		return 0
	case wmTimer:
		if wp == clockTimer && w.needsClock() {
			if w.missionsTicking() {
				w.refresh(time.Now())
				w.sync()
			} else {
				w.redraw()
			}
		}
		return 0
	case wmEditColor:
		setColor.Call(wp, rgb(foreground))
		gdi.NewProc("SetBkColor").Call(wp, rgb(0x0d141e))
		return w.editBrush
	case wmCommand:
		if lp == w.edit && wp>>16 == 0x300 {
			var text [257]uint16
			user32.NewProc("GetWindowTextW").Call(w.edit, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
			w.search(windows.UTF16ToString(text[:]))
			w.sync()
		}
		return 0
	case wmEraseBackground:
		return 1
	case wmPaint:
		if w.hwnd != 0 {
			w.paint()
			return 0
		}
	case wmMouseMove:
		w.mouseMove(w.pointer(lp))
		return 0
	case wmMouseLeave:
		w.tracking = false
		w.hover = action{}
		w.redraw()
		return 0
	case wmLeftDown:
		w.mouseDown(w.pointer(lp))
		return 0
	case leftUp:
		w.mouseUp(w.pointer(lp))
		return 0
	case wmCaptureChanged:
		w.pressed = action{}
		return 0
	case wmWheel:
		pt := point{int32(int16(lp)), int32(int16(lp >> 16))}
		user32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		w.wheelAt(int(pt.x)*96/w.dpi, int(int16(wp>>16)))
		return 0
	}
	ret, _, _ := defProc.Call(hwnd, uintptr(msg), wp, lp)
	return ret
}
func (w *dashboard) loop() error {
	get := user32.NewProc("GetMessageW")
	translate := user32.NewProc("TranslateMessage")
	dispatch := user32.NewProc("DispatchMessageW")
	for {
		var m message
		ok, _, err := get.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ok) < 0 {
			return err
		}
		if ok == 0 || (m.window == w.hwnd && m.id == stopDashboard) {
			return nil
		}
		if m.id == wmKeyDown && (m.window == w.hwnd || m.window == w.edit) && w.key(m.wParam, m.window == w.edit) {
			continue
		}
		translate.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
