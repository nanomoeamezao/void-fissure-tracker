package desktop

import (
	"context"
	"golang.org/x/sys/windows"
	"testing"
	"time"
	"voidfissures/internal/fissure"
	"voidfissures/internal/tracker"
)

func TestPower(t *testing.T) {
	for _, s := range []struct {
		m    uint32
		w    uintptr
		want tracker.Signal
	}{{0x218, 4, tracker.Suspend}, {0x218, 18, tracker.AutomaticResume}, {0x218, 7, tracker.InteractiveResume}, {0x2b1, 8, tracker.Unlock}} {
		if v, ok := powerSignal(s.m, s.w); !ok || v != s.want {
			t.Fatal(v, ok)
		}
	}
	if _, ok := powerSignal(0x218, 10); ok {
		t.Fatal("power status change is not resume")
	}
}
func TestWindowsSleepCounter(t *testing.T) {
	start, ok := sleepCounter()
	if !ok {
		t.Fatal("Windows sleep counter unavailable")
	}
	time.Sleep(35 * time.Millisecond)
	next, ok := sleepCounter()
	if !ok || start != next {
		t.Fatal("counter advanced during awake time", start, next)
	}
}
func TestLaunch(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		h := &host{}
		opts := h.options(hidden)
		if opts.StartHidden != hidden {
			t.Fatal("startup options")
		}
	}
	name := "VoidFissures.Test." + t.Name()
	calls := 0
	open := func() bool { calls++; return calls == 2 }
	h, err := singleInstance(name, false, open)
	if h == 0 || err != nil {
		t.Fatal(h, err)
	}
	defer windows.CloseHandle(h)
	for _, hidden := range []bool{true, false} {
		another, err := singleInstance(name, hidden, open)
		if another != 0 || err != nil {
			t.Fatal("duplicate tracker", another, err)
		}
		if hidden && calls != 0 {
			t.Fatal("background launch made window visible")
		}
	}
	if calls != 2 || trayCommand(0, showExisting, 0) != openWindow {
		t.Fatal(calls)
	}
}
func TestTrayRecovery(t *testing.T) {
	open := false
	attempts := 0
	tr := tray{created: 45000, open: func() { open = true }}
	tr.maintain = func() { attempts++ }
	tr.handle(0, tr.created, 0, 0)
	tr.handle(0, wmTimer, retryTimer, 0)
	if open || attempts != 2 {
		t.Fatal("recovery acted as an interactive return", open, attempts)
	}
}
func TestMissingTrayIcon(t *testing.T) {
	tr := tray{}
	for range 10 {
		if tr.registrationFailed() {
			t.Fatal("did not allow Explorer to start")
		}
	}
	tr.hasIcon = true
	if tr.registrationFailed() {
		t.Fatal("icon restored")
	}
	tr.hasIcon = false
	for range 14 {
		if tr.registrationFailed() {
			t.Fatal("did not reset retry count")
		}
	}
	if !tr.registrationFailed() {
		t.Fatal("permanent failure leaves an unreachable tracker")
	}
}
func TestTray(t *testing.T) {
	hides := 0
	h := &host{hide: func() { hides++ }}
	o := h.options(false)
	if !o.OnBeforeClose(context.Background()) || hides != 1 {
		t.Fatal("expected hide")
	}
	h.quitting.Store(true)
	if o.OnBeforeClose(context.Background()) {
		t.Fatal("quit blocked")
	}
	if trayCommand(45000, 45000, 0) != restoreIcon || trayCommand(45000, 0x8001, 0x202) != openWindow || trayCommand(45000, 0x8001, 0x205) != openMenu {
		t.Fatal("tray routing")
	}
}
func TestSignIn(t *testing.T) {
	s, err := startupCommand(`D:\Game Tools\VoidFissures.exe`)
	if err != nil || s != `"D:\Game Tools\VoidFissures.exe" --startup` {
		t.Fatal(s, err)
	}
	if _, err = startupCommand("relative.exe"); err == nil {
		t.Fatal("relative executable accepted")
	}
}
func TestToast(t *testing.T) {
	now := time.Now()
	e := fissure.Event{Mode: fissure.SteelPath, Tier: "Omnia", Node: "Tuvul Commons", Region: "Zariman", Mission: "Void Cascade", End: now.Add(42 * time.Minute)}
	title, body := toastText(e, now)
	if title != "Steel Path · Omnia" || body != "Tuvul Commons (Zariman) · Void Cascade · 42 min left" {
		t.Fatal(title, body)
	}
	e.End = now.Add(10 * time.Second)
	_, body = toastText(e, now)
	if body != "Tuvul Commons (Zariman) · Void Cascade · less than 1 min left" {
		t.Fatal(body)
	}
}
