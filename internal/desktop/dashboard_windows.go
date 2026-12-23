package desktop

import (
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"

	"voidfissures/internal/fissure"
	"voidfissures/internal/tracker"
)

const (
	showDashboard                = 0x8003
	stopDashboard                = 0x8004
	viewChanged                  = 0x8005
	toggleDashboardTopmost       = 0x8006
	toggleDashboardNotifications = 0x8007
	clockTimer                   = 2
)

var (
	showWindow  = user32.NewProc("ShowWindow")
	setFocus    = user32.NewProc("SetFocus")
	invalidate  = user32.NewProc("InvalidateRect")
	sendMessage = user32.NewProc("SendMessageW")
	setCursor   = user32.NewProc("SetCursor")
)

type dashboard struct {
	*screen
	controller                      *tracker.Controller
	hwnd, edit, editBrush, editFont uintptr
	arrow, hand                     uintptr
	dpi, width, height              int
	frame                           layout
	shown, minimized, clock         bool
	editing, tracking               bool
	input                           box
	hover, focus, pressed           action
	dragStart                       int
	wheel                           int
}

func (s *screen) activate(a action, c *tracker.Controller) {
	switch a.kind {
	case activeTab, filterTab:
		s.filters = a.kind == filterTab
		s.offset = [3]int{}
	case expandList:
		s.expanded[a.panel] = !s.expanded[a.panel]
		s.offset[a.panel] = 0
		s.rebuild()
	case cell, requiemToggle:
		w, ok := s.toggle(a)
		if !ok {
			return
		}
		err := c.Change(w)
		s.update(c.View())
		if err != nil {
			s.view.SettingsError = err.Error()
		}
	}
}

func (s *screen) moveFocus(l layout, a action, by int) action {
	items := l.order(s)
	i := slices.Index(items, a)
	if i < 0 && by < 0 {
		i = 0
	}
	next := items[(i+len(items)+by)%len(items)]
	if next.kind == cell {
		p := l.panels[next.panel]
		s.offset[next.panel] = max(next.row-p.capacity+1, min(next.row, s.offset[next.panel]))
	}
	return next
}

func (w *dashboard) needsClock() bool { return w.shown && !w.minimized && !w.view.Paused }
func (w *dashboard) timer() {
	if w.clock == w.needsClock() {
		return
	}
	if !w.clock {
		timer, _, _ := user32.NewProc("SetTimer").Call(w.hwnd, clockTimer, 1000, 0)
		w.clock = timer != 0
	} else {
		user32.NewProc("KillTimer").Call(w.hwnd, clockTimer)
		w.clock = false
	}
}

func (w *dashboard) redraw() {
	if w.shown && !w.minimized {
		invalidate.Call(w.hwnd, 0, 0)
	}
}
func (w *dashboard) sync() {
	w.timer()
	if !w.shown || w.minimized {
		return
	}
	w.frame = w.layout(dp(w.width, w.dpi), dp(w.height, w.dpi))
	edit := w.filters && (w.focus.kind == searchBox || w.query != "")
	if edit {
		b := w.frame.search
		b = box{b.left + 10, b.top + 8, b.right - 9, b.top + 29}
		if w.input != b {
			w.input = b
			user32.NewProc("MoveWindow").Call(w.edit, uintptr(px(b.left, w.dpi)), uintptr(px(b.top, w.dpi)), uintptr(px(b.width(), w.dpi)), uintptr(px(b.height(), w.dpi)), 1)
		}
	}
	if edit != w.editing {
		w.editing = edit
		if edit {
			showWindow.Call(w.edit, 4)
		} else {
			showWindow.Call(w.edit, 0)
		}
	}
	w.redraw()
}
func (w *dashboard) choose(a action, keyboard bool) {
	w.focus = action{}
	if keyboard || a.kind == searchBox {
		w.focus = a
	}
	if a.kind == searchBox {
		w.sync()
		setFocus.Call(w.edit)
		return
	}
	setFocus.Call(w.hwnd)
	if a.kind == rankChoice {
		if a.col >= 0 && a.col < len(fissure.ArbitrationRanks) && a.col != w.prefs.MinArbitrationRank {
			w.prefs.MinArbitrationRank = a.col
			w.showSettingsError(w.controller.Change(w.controller.View().Watch))
		}
	} else {
		w.activate(a, w.controller)
	}
	w.hover = action{}
	w.sync()
}
func (w *dashboard) open() {
	w.controller.Power(tracker.Open)
	w.update(w.controller.View())
	w.activate(action{kind: activeTab}, w.controller)
	w.shown = true
	w.focus, w.hover = action{}, action{}
	if w.minimized {
		showWindow.Call(w.hwnd, 9)
	} else {
		showWindow.Call(w.hwnd, 5)
	}
	w.sync()
	user32.NewProc("SetForegroundWindow").Call(w.hwnd)
	setFocus.Call(w.hwnd)
}
func (w *dashboard) hide() {
	w.shown = false
	w.timer()
	showWindow.Call(w.hwnd, 0)
}

func (w *dashboard) pointer(lp uintptr) (int, int) {
	return int(int16(lp)) * 96 / w.dpi, int(int16(lp>>16)) * 96 / w.dpi
}
func (w *dashboard) mouseDown(x, y int) {
	a := w.frame.hit(w.screen, x, y)
	if a.kind == searchBox {
		w.choose(a, false)
		return
	}
	w.focus = action{}
	setFocus.Call(w.hwnd)
	w.pressed = a
	if a.kind == scrollBar {
		p := w.frame.panels[a.panel]
		thumb := p.thumb(w.offset[a.panel])
		if y < thumb.top || y >= thumb.bottom {
			step := p.capacity
			if y < thumb.top {
				step = -step
			}
			w.scroll(w.frame, a.panel, step)
			w.pressed = action{}
			w.redraw()
			return
		}
		w.dragStart = y - thumb.top
	}
	if a.kind != none {
		user32.NewProc("SetCapture").Call(w.hwnd)
	}
	w.sync()
}
func (w *dashboard) mouseMove(x, y int) {
	if !w.tracking {
		info := struct {
			size, flags uint32
			window      uintptr
			delay       uint32
		}{flags: 2, window: w.hwnd}
		info.size = uint32(unsafe.Sizeof(info))
		user32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&info)))
		w.tracking = true
	}
	if w.pressed.kind == scrollBar {
		i := w.pressed.panel
		p := w.frame.panels[i]
		track := p.track()
		span := max(1, track.height()-p.thumb(w.offset[i]).height())
		w.offset[i] = min(p.limit(), max(0, ((y-track.top-w.dragStart)*p.limit()+span/2)/span))
		w.redraw()
		return
	}
	a := w.frame.hit(w.screen, x, y)
	if a != w.hover {
		w.hover = a
		w.redraw()
	}
	if a.kind != none {
		setCursor.Call(w.hand)
	} else {
		setCursor.Call(w.arrow)
	}
}
func (w *dashboard) mouseUp(x, y int) {
	a := w.pressed
	w.pressed = action{}
	if a.kind == none {
		return
	}
	user32.NewProc("ReleaseCapture").Call()
	if a.kind != scrollBar && a == w.frame.hit(w.screen, x, y) {
		w.choose(a, false)
	}
}
func (w *dashboard) wheelAt(x, delta int) {
	for i, p := range w.frame.panels {
		if x >= p.left && x < p.right {
			w.wheel += delta
			w.scroll(w.frame, i, -3*(w.wheel/120))
			w.wheel %= 120
			w.hover = action{}
			w.redraw()
			return
		}
	}
}
func down(code uintptr) bool {
	state, _, _ := user32.NewProc("GetKeyState").Call(code)
	return state&0x8000 != 0
}
func (w *dashboard) key(code uintptr, editing bool) bool {
	ctrl := down(0x11)
	if ctrl && code == 'F' {
		if !w.filters {
			w.choose(action{kind: filterTab}, true)
		}
		w.choose(action{kind: searchBox}, true)
		sendMessage.Call(w.edit, 0xb1, 0, ^uintptr(0))
		return true
	}
	if code == 9 {
		if ctrl {
			tab := filterTab
			if w.filters {
				tab = activeTab
			}
			w.choose(action{kind: tab}, true)
			return true
		}
		step := 1
		if down(0x10) {
			step = -1
		}
		w.focus = w.moveFocus(w.frame, w.focus, step)
		if w.focus.kind == searchBox {
			w.choose(w.focus, true)
		} else {
			setFocus.Call(w.hwnd)
			w.sync()
		}
		return true
	}
	if editing {
		if code == 27 {
			user32.NewProc("SetWindowTextW").Call(w.edit, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(""))))
			return true
		}
		if ctrl && code == 'A' {
			sendMessage.Call(w.edit, 0xb1, 0, ^uintptr(0))
			return true
		}
		return false
	}
	switch code {
	case 27:
		if w.filters {
			w.choose(action{kind: activeTab}, true)
		} else {
			w.hide()
		}
	case 13, 32:
		if w.focus.kind != none {
			w.choose(w.focus, true)
		}
	case 0x21, 0x22, 0x23, 0x24, 0x26, 0x28:
		i := w.focus.panel
		if w.focus.kind == none && w.filters {
			i = 1
		}
		if i >= len(w.frame.panels) {
			return false
		}
		p := w.frame.panels[i]
		amount := map[uintptr]int{0x21: -p.capacity, 0x22: p.capacity, 0x23: p.count, 0x24: -p.count, 0x26: -1, 0x28: 1}[code]
		if w.focus.kind == cell {
			row := min(p.count-1, max(0, w.focus.row+amount))
			if row < 0 {
				return true
			}
			w.focus.row = row
			if !w.rows[i][row].modes[w.focus.col] {
				w.focus.col = slices.Index(w.rows[i][row].modes[:], true)
			}
			w.offset[i] = max(row-p.capacity+1, min(row, w.offset[i]))
		} else if !w.filters {
			for col := range w.frame.panels {
				w.scroll(w.frame, col, amount)
			}
		} else {
			w.scroll(w.frame, i, amount)
		}
		w.redraw()
	case 0x25, 0x27:
		step := 1
		if code == 0x25 {
			step = -1
		}
		if w.focus.kind == rankChoice {
			n := len(w.frame.ranks)
			w.choose(action{kind: rankChoice, col: (w.focus.col + step + n) % n}, true)
			return true
		}
		w.focus = w.moveFocus(w.frame, w.focus, step)
		if w.focus.kind == searchBox {
			w.choose(w.focus, true)
		} else {
			w.sync()
		}
	default:
		return false
	}
	return true
}
