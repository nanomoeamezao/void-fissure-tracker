package desktop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

func TestHiddenWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := &dashboard{screen: testScreen(t)}
	if err := w.create(&settings.Preferences{ScalePercent: 100}); err != nil {
		t.Fatal(err)
	}
	defer w.destroy()
	visible, _, _ := user32.NewProc("IsWindowVisible").Call(w.hwnd)
	if visible != 0 || w.clock || w.edit == 0 || w.width == 0 {
		t.Fatal("hidden startup created visible UI or clock", w.hwnd, w.edit, w.width)
	}
	var bounds rect
	user32.NewProc("GetWindowRect").Call(w.hwnd, uintptr(unsafe.Pointer(&bounds)))
	if int(bounds.right-bounds.left) > px(864, w.dpi) {
		t.Fatal("dashboard opens wider than 864 logical pixels", bounds)
	}
	w.filters = true
	user32.NewProc("SetWindowTextW").Call(w.edit, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Fenton’s"))))
	if len(w.rows[1]) != 1 || w.rows[1][0].id != "CrewBattleNode531" {
		t.Fatal("native edit missing", w.query)
	}
	sendMessage.Call(w.hwnd, wmClose, 0, 0)
	alive, _, _ := user32.NewProc("IsWindow").Call(w.hwnd)
	if alive == 0 || w.shown {
		t.Fatal("close must hide to tray")
	}
}

func TestTrayPreferences(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	path := filepath.Join(t.TempDir(), "config.json")
	data := `{"version":1,"scalePercent":110,"notificationsEnabled":true,"categories":{
		"normal":{"missions":["Defense"],"nodes":[],"requiem":true},
		"steelPath":{"missions":[],"nodes":[]},
		"voidStorms":{"missions":[],"nodes":[]}
	}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	launch := func() *dashboard {
		c, prefs := newController(path, tracker.Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
			return feed.Snapshot{At: time.Now()}, 0, nil
		}})
		if prefs.ScalePercent != 110 || !c.View().Watch.Matches(fissure.Event{Mode: fissure.Normal, Mission: "Defense", Tier: "Requiem"}) {
			t.Fatal("tray toggle lost the saved scale or filter")
		}
		w := &dashboard{screen: testScreen(t), controller: c}
		if err := w.create(prefs); err != nil {
			t.Fatal(err)
		}
		go c.Run(t.Context())
		return w
	}
	w := launch()
	defer func() { w.destroy() }()
	bounds := func() rect {
		var r rect
		user32.NewProc("GetWindowRect").Call(w.hwnd, uintptr(unsafe.Pointer(&r)))
		return r
	}
	original := bounds()
	check := func(wantTopmost, wantNotifications bool) {
		t.Helper()
		tr := tray{dashboard: w.hwnd, controller: w.controller}
		menu := tr.createMenu(true)
		defer user32.NewProc("DestroyMenu").Call(menu)
		checkItem := func(id uintptr, wantLabel string, checked bool) {
			t.Helper()
			var label [32]uint16
			user32.NewProc("GetMenuStringW").Call(menu, id, uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)), 0)
			state, _, _ := user32.NewProc("GetMenuState").Call(menu, id, 0)
			if windows.UTF16ToString(label[:]) != wantLabel || (state&8 != 0) != checked {
				t.Fatalf("want tray item %q checked %t", wantLabel, checked)
			}
		}
		checkItem(toggleNotifications, "Notifications", wantNotifications)
		checkItem(toggleTopmost, "Always on top", wantTopmost)
		checkItem(toggleStartup, "Start with Windows", true)
		style, _, _ := user32.NewProc("GetWindowLongW").Call(w.hwnd, ^uintptr(19))
		visible, _, _ := user32.NewProc("IsWindowVisible").Call(w.hwnd)
		if (style&8 != 0) != wantTopmost || visible != 0 || bounds() != original {
			t.Fatalf("expected hidden, unmoved dashboard with topmost %t, style %#x", wantTopmost, style)
		}
	}
	check(false, true)
	toggle := func(id uintptr, topmost, notifications bool) {
		t.Helper()
		tr := tray{dashboard: w.hwnd, controller: w.controller}
		go func() {
			tr.menuCommand(id, true)
			post.Call(tr.dashboard, stopDashboard, 0, 0)
		}()
		if err := w.loop(); err != nil {
			t.Fatal(err)
		}
		check(topmost, notifications)
		w.destroy()
		w = launch()
		check(topmost, notifications)
	}
	toggle(toggleNotifications, false, false)
	toggle(toggleTopmost, true, false)
	toggle(toggleNotifications, true, true)
	toggle(toggleTopmost, false, true)
}

func TestScaledDashboard(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := &dashboard{screen: testScreen(t)}
	if err := w.create(&settings.Preferences{ScalePercent: 80}); err != nil {
		t.Fatal(err)
	}
	defer w.destroy()
	w.filters, w.shown = true, true
	for _, step := range []struct{ monitor, want int }{{120, 96}, {96, 77}, {120, 96}} {
		r := rect{0, 0, 950, 540}
		sendMessage.Call(w.hwnd, wmDPIChanged, uintptr(step.monitor*0x10001), uintptr(unsafe.Pointer(&r)))
		var bounds minMax
		sendMessage.Call(w.hwnd, wmMinMax, 0, uintptr(unsafe.Pointer(&bounds)))
		if int(bounds.minTrack.x) != px(736, step.want) || w.frame.width != dp(w.width, step.want) {
			t.Fatalf("wrong size on %d DPI monitor, minimum %d, layout width %d", step.monitor, bounds.minTrack.x, w.frame.width)
		}
		x, y := w.pointer(uintptr(px(136, step.want) | px(28, step.want)<<16))
		if w.frame.hit(w.screen, x, y).kind != filterTab {
			t.Fatalf("Filters missed at %d DPI", step.monitor)
		}
	}
}

func TestReadOnlyWatchlistKeepsFilters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.json")
	data := `{"version":1,"alwaysOnTop":true,"categories":{
		"normal":{"missions":["Defense"],"nodes":[]},
		"steelPath":{"missions":[],"nodes":[]},
		"voidStorms":{"missions":[],"nodes":[]}
	}}`
	if err := os.WriteFile(path, []byte(data), 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(path, 0600)
	c, prefs := newController(path, tracker.Hooks{})
	v := c.View()
	if prefs.ScalePercent != 100 || !prefs.AlwaysOnTop || v.SettingsError == "" || !v.Watch.Matches(fissure.Event{Mode: fissure.Normal, Mission: "Defense"}) {
		t.Fatal("failed to keep filters and report the write error", prefs, v)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != data {
		t.Fatal("changed read-only watchlist", err)
	}
}

func TestDashboardInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.json")
	want := settings.Preferences{ScalePercent: 125, AlwaysOnTop: true}
	if err := settings.Save(path, fissure.Defaults(), want); err != nil {
		t.Fatal(err)
	}
	c, prefs := newController(path, tracker.Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
		return feed.Snapshot{At: time.Now()}, 0, nil
	}})
	if *prefs != want {
		t.Fatal("window settings missing", prefs)
	}
	go c.Run(t.Context())
	s := testScreen(t)
	s.activate(action{kind: filterTab}, c)
	collapsed := len(s.rows[1])
	s.activate(action{kind: expandList, panel: 1}, c)
	if !s.filters || len(s.rows[1]) <= collapsed {
		t.Fatal("failed to expand nodes")
	}
	s.activate(action{cell, 0, 3, 1}, c)
	s.search("Tuvul")
	s.activate(action{cell, 1, 0, 0}, c)
	s.search("")
	w, saved, err := settings.Load(path)
	if saved != want {
		t.Fatal("filter edit lost window settings", saved)
	}
	if err != nil || !slices.Contains(w[fissure.Normal].Nodes, "SolNode232") || !slices.Contains(w[fissure.SteelPath].Missions, "Defense") || slices.Contains(w[fissure.Normal].Missions, "Defense") {
		t.Fatal(w, err)
	}
	s.activate(action{kind: activeTab}, c)
	if s.filters || s.total() != 0 {
		t.Fatal("Active not restored")
	}
}
func TestRequiemEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.json")
	c, _ := newController(path, tracker.Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
		return feed.Snapshot{At: time.Now()}, 0, nil
	}})
	go c.Run(t.Context())
	s := testScreen(t)
	s.activate(action{kind: filterTab}, c)
	l := s.layout(1148, 553)
	normal := l.hit(s, l.requiem[0].midX(), l.requiem[0].midY())
	steel := s.moveFocus(l, normal, 1)
	check := func(n, sp bool) {
		t.Helper()
		w, _, err := settings.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, got := range []fissure.Watch{s.view.Watch, w} {
			if got[fissure.Normal].Requiem != n || got[fissure.SteelPath].Requiem != sp || got[fissure.VoidStorms].Requiem {
				t.Fatal("unexpected Requiem settings", got)
			}
		}
	}
	s.activate(normal, c)
	check(true, false)
	s.activate(steel, c)
	check(true, true)
	s.activate(action{cell, 0, 3, 1}, c)
	check(true, true)
	s.activate(normal, c)
	check(false, true)
	s.activate(steel, c)
	check(false, false)
	if !slices.Contains(s.view.Watch[fissure.SteelPath].Missions, "Defense") {
		t.Fatal("tier change lost mission filter")
	}
}

func TestArbitrationFilter(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	path := filepath.Join(t.TempDir(), "config.json")
	c, prefs := newController(path, tracker.Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
		return feed.Snapshot{At: time.Now()}, 0, nil
	}})
	go c.Run(t.Context())
	w := &dashboard{screen: testScreen(t), controller: c}
	if err := w.create(prefs); err != nil {
		t.Fatal(err)
	}
	defer w.destroy()
	w.update(c.View())
	w.activate(action{kind: filterTab}, c)
	w.frame = w.layout(708, 352)
	for i, r := range w.frame.ranks {
		w.choose(w.frame.hit(w.screen, r.midX(), r.midY()), false)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var saved struct{ MinArbitrationRank string }
		if err := json.Unmarshal(data, &saved); err != nil || saved.MinArbitrationRank != fissure.ArbitrationRanks[i] {
			t.Fatal("wrong saved minimum", i, saved, err)
		}
		w.activate(action{kind: activeTab}, c)
		at := time.Date(2026, 12, 23, 17, 0, 0, 0, time.UTC)
		for _, test := range []struct {
			at      time.Time
			rank    string
			visible bool
		}{
			{at.Add(-time.Hour), "F", i == 0},
			{at, "C", i <= 2},
			{at.Add(time.Hour), "A", i <= 4},
			{at.Add(-4 * time.Hour), "S", true},
		} {
			mission, rank, remaining := w.arbitration(test.at)
			if remaining != "1:00:00" {
				t.Fatalf("minimum %s, scheduled %s, countdown %q", saved.MinArbitrationRank, test.rank, remaining)
			}
			if (mission != "") != test.visible || (test.visible && rank != test.rank) || (!test.visible && rank != "") {
				t.Fatalf("minimum %s, scheduled %s, got %q %q", saved.MinArbitrationRank, test.rank, mission, rank)
			}
		}
		w.activate(action{kind: filterTab}, c)
	}
	w.focus = w.moveFocus(w.frame, action{kind: filterTab}, 1)
	if !w.key(0x25, false) || w.focus != (action{kind: rankChoice, col: 4}) {
		t.Fatal("left arrow did not select A from S", w.focus)
	}
	w.activate(action{kind: requiemToggle, col: 0}, c)
	if err := c.ToggleNotifications(); err != nil {
		t.Fatal(err)
	}
	restarted, saved := newController(path, tracker.Hooks{})
	if v := restarted.View(); !v.Watch[fissure.Normal].Requiem || v.NotificationsEnabled || saved.MinArbitrationRank != 4 {
		t.Fatal("lost filter or tray setting on restart", saved, v)
	}
}

func TestFocusAndScroll(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	s.expanded[1] = true
	s.rebuild()
	l := s.layout(1148, 550)
	a := s.moveFocus(l, action{kind: filterTab}, 1)
	if a.kind != rankChoice {
		t.Fatal(a)
	}
	a = s.moveFocus(l, a, 1)
	if a.kind != searchBox {
		t.Fatal(a)
	}
	a = s.moveFocus(l, action{kind: activeTab}, -1)
	if a.kind != cell || a.panel != 1 || a.row != len(s.rows[1])-1 || s.offset[1] == 0 {
		t.Fatal("focused cell scrolled out of view", a)
	}
	a = s.moveFocus(l, a, 1)
	if a.kind != activeTab {
		t.Fatal(a)
	}
}
func TestCountdownLifecycle(t *testing.T) {
	s := testScreen(t)
	w := &dashboard{screen: s}
	if w.needsClock() {
		t.Fatal("hidden clock")
	}
	w.shown = true
	if !w.needsClock() {
		t.Fatal("Arbitration clock missing without active matches")
	}
	w.minimized = true
	if w.needsClock() {
		t.Fatal("minimized clock running")
	}
	w.minimized = false
	s.filters = true
	if !w.needsClock() {
		t.Fatal("Arbitration clock missing on Filters")
	}
	s.view.Paused = true
	if w.needsClock() {
		t.Fatal("clock running while paused")
	}
}
