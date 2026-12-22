package desktop

import (
	"context"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	win "golang.org/x/sys/windows"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing/fstest"
	"voidfissures/internal/assets"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

type host struct {
	quitting   atomic.Bool
	show, hide func()
}

func (h *host) options(hidden bool) *options.App {
	fs := fstest.MapFS{}
	for path, body := range assets.Files {
		if name, ok := strings.CutPrefix(path, "ui/"); ok {
			fs[name] = &fstest.MapFile{Data: []byte(body)}
		}
	}
	return &options.App{
		Title: "Void Fissures", Width: 1160, Height: 590, MinWidth: 850, MinHeight: 400,
		BackgroundColour: options.NewRGB(17, 24, 34),
		StartHidden:      hidden,
		AssetServer:      &assetserver.Options{Assets: fs},
		Windows:          &windows.Options{Theme: windows.Dark, DisableWindowIcon: true, WebviewUserDataPath: filepath.Join(os.Getenv("LOCALAPPDATA"), "VoidFissures", "WebView2")},
		OnBeforeClose: func(context.Context) bool {
			if h.quitting.Load() {
				return false
			}
			h.hide()
			return true
		},
	}
}
func newController(path string, hooks tracker.Hooks) *tracker.Controller {
	w, err := settings.Load(path)
	if err != nil {
		w = fissure.Watch{}
		for _, m := range []fissure.Mode{fissure.Normal, fissure.SteelPath, fissure.VoidStorms} {
			w[m] = fissure.Selection{Nodes: []string{}, Missions: []string{}}
		}
	}
	hooks.Save = func(w fissure.Watch) error { return settings.Save(path, w) }
	c := tracker.New(w, hooks)
	if err != nil {
		c.BlockSave(err)
	}
	return c
}
func Run(startHidden bool) error {
	lock, err := singleInstance("Local\\VoidFissures.0b7fed02-8652-411d-b44c-5f400f55cb5c", startHidden, showRunning)
	if err != nil || lock == 0 {
		return err
	}
	defer win.CloseHandle(lock)
	catalog, err := fissure.LoadCatalog()
	if err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	source := feed.Client{URL: feed.URL, HTTP: http.DefaultClient, Catalog: catalog}
	h := &host{}
	var hidden atomic.Bool
	hidden.Store(startHidden)
	var ctx context.Context
	var noticeErr, errorOnStart error
	initialized := make(chan struct{})
	stopped := make(chan struct{})
	root, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctrl := newController(filepath.Join(cfg, "VoidFissures", "watchlist.json"), tracker.Hooks{
		Fetch:        source.Fetch,
		SleepCounter: sleepCounter,
		Notify: func(e fissure.Event, valid func() bool) error {
			if noticeErr != nil {
				return noticeErr
			}
			return send(ctx, e, valid)
		},
		Publish: func(v tracker.View) {
			if !h.quitting.Load() {
				wr.EventsEmit(ctx, "view", v)
			}
		},
	})
	h.show = func() {
		<-initialized
		if h.quitting.Load() {
			return
		}
		ctrl.Power(tracker.Open)
		hidden.Store(false)
		wr.WindowUnminimise(ctx)
		wr.WindowShow(ctx)
		wr.EventsEmit(ctx, "open-active")
	}
	h.hide = func() {
		<-initialized
		hidden.Store(true)
		wr.EventsEmit(ctx, "hide-window")
		wr.WindowHide(ctx)
	}
	opts := h.options(startHidden)
	opts.Bind = []any{&Bridge{source: ctrl, catalog: catalog, hidden: hidden.Load}}
	t := tray{power: ctrl.Power, open: h.show, quit: func() {
		<-initialized
		if !h.quitting.Swap(true) {
			wr.Quit(ctx)
		}
	}, done: make(chan struct{})}
	opts.OnStartup = func(app context.Context) {
		ctx = app
		ready := make(chan error, 1)
		go t.run(ready)
		errorOnStart = <-ready
		if errorOnStart != nil {
			h.quitting.Store(true)
			close(initialized)
			close(stopped)
			wr.Quit(ctx)
			return
		}
		noticeErr = wr.InitializeNotifications(ctx)
		ctrl.NotificationSetup(noticeErr)
		close(initialized)
		go func() { defer close(stopped); ctrl.Run(root) }()
	}
	opts.OnShutdown = func(app context.Context) {
		<-initialized
		h.quitting.Store(true)
		cancel()
		if errorOnStart == nil {
			t.close()
			wr.CleanupNotifications(app)
		}
		<-stopped
	}
	if err = wails.Run(opts); err != nil {
		return err
	}
	if errorOnStart != nil {
		return errorOnStart
	}
	return t.failure
}
