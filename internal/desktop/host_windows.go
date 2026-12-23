package desktop

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/sys/windows"

	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

func newController(path string, hooks tracker.Hooks) (*tracker.Controller, *settings.Preferences) {
	w, prefs, err := settings.Load(path)
	if w == nil {
		w = fissure.Watch{}
		for _, mode := range modes {
			w[mode] = fissure.Selection{Nodes: []string{}, Missions: []string{}}
		}
	}
	hooks.Save = func(w fissure.Watch, notificationsEnabled bool) error {
		prefs.NotificationsEnabled = notificationsEnabled
		return settings.Save(path, w, prefs)
	}
	c := tracker.New(w, prefs.NotificationsEnabled, hooks)
	if err != nil {
		c.BlockSave(err)
	}
	return c, &prefs
}

func Run(startHidden bool) error {
	lock, err := singleInstance("Local\\VoidFissures.0b7fed02-8652-411d-b44c-5f400f55cb5c", startHidden, showRunning)
	if err != nil || lock == 0 {
		return err
	}
	defer windows.CloseHandle(lock)
	catalog, err := fissure.LoadCatalog()
	if err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if dpi := user32.NewProc("SetProcessDpiAwarenessContext"); dpi.Find() == nil {
		dpi.Call(^uintptr(3))
	}
	w := &dashboard{screen: newScreen(catalog)}
	source := feed.Client{URL: feed.URL, HTTP: http.DefaultClient, Catalog: catalog}
	var noticeErr error
	ctrl, prefs := newController(filepath.Join(cfg, "VoidFissures", "config.json"), tracker.Hooks{
		Fetch:        source.Fetch,
		SleepCounter: sleepCounter,
		Notify: func(e fissure.Event, valid func() bool) error {
			if noticeErr != nil {
				return noticeErr
			}
			return send(e, valid)
		},
		Publish: func(tracker.View) { post.Call(w.hwnd, viewChanged, 0, 0) },
	})
	w.controller = ctrl
	if err = w.create(prefs); err != nil {
		return err
	}
	defer w.destroy()
	hwnd := w.hwnd
	noticeErr = setupNotifications()
	ctrl.NotificationSetup(noticeErr)
	t := tray{dashboard: hwnd, controller: ctrl,
		open: func() { post.Call(hwnd, showDashboard, 0, 0) },
		quit: func() { post.Call(hwnd, stopDashboard, 0, 0) },
		done: make(chan struct{}),
	}
	ready := make(chan error, 1)
	go t.run(ready)
	if err = <-ready; err != nil {
		return err
	}

	root, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(stopped)
		ctrl.Run(root)
	}()
	if !startHidden {
		w.open()
	}
	err = w.loop()
	cancel()
	t.close()
	<-stopped
	if err != nil {
		return err
	}
	return t.failure
}
