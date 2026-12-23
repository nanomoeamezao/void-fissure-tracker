package tracker

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"testing/synctest"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
)

func launch(t *testing.T, h Hooks) *Controller {
	t.Helper()
	c := New(fissure.Defaults(), true, h)
	go c.Run(t.Context())
	synctest.Wait()
	return c
}
func wait(d time.Duration) { time.Sleep(d); synctest.Wait() }
func current(events ...fissure.Event) feed.Snapshot {
	return feed.Snapshot{At: time.Now(), Events: events}
}
func active(id string, offset time.Duration) fissure.Event {
	e := mission(id, 0)
	e.Start = time.Now().Add(offset)
	e.End = e.Start.Add(time.Hour)
	return e
}
func TestNextOmnia(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		normal := fissure.Event{
			ID: "a", Mode: fissure.Normal, Tier: "Omnia", NodeID: "SolNode309",
			Start: now, End: now.Add(5*time.Minute + 12*time.Second),
		}
		steel := normal
		steel.ID, steel.Mode, steel.End = "b", fissure.SteelPath, now.Add(47*time.Minute+time.Second)
		short, tau, other := normal, normal, normal
		short.ID, short.NodeID, short.End = "c", "SolNode717", now.Add(4*time.Minute)
		tau.ID, tau.NodeID, tau.End = "d", "TauNode124", now.Add(time.Hour)
		other.ID, other.Tier, other.End = "e", "Axi", now.Add(time.Hour)
		c := launch(t, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
			switch time.Since(now) {
			case 0:
				return current(normal, steel, short, tau, other), 0, nil
			case time.Minute:
				next := normal
				next.ID, next.End = "f", now.Add(90*time.Minute+20*time.Second)
				return current(next, tau), 0, nil
			default:
				return feed.Snapshot{}, 0, errors.New("offline")
			}
		}})
		v := c.View()
		ids(t, v.Active)
		if !v.NextOmnia[fissure.Normal].Equal(now.Add(time.Minute+3*time.Second)) ||
			!v.NextOmnia[fissure.SteelPath].Equal(now.Add(42*time.Minute+3*time.Second)) {
			t.Fatal(v.NextOmnia)
		}
		wait(time.Minute)
		v = c.View()
		if len(v.NextOmnia) != 1 || !v.NextOmnia[fissure.Normal].Equal(now.Add(86*time.Minute+3*time.Second)) {
			t.Fatal(v.NextOmnia)
		}
		wait(time.Minute)
		if len(c.View().NextOmnia) != 0 {
			t.Fatal("stale estimate after a failed refresh")
		}
	})
}
func TestInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		launch(t, Hooks{Fetch: func(ctx context.Context) (feed.Snapshot, time.Duration, error) {
			n++
			if n == 2 {
				return current(), 180 * time.Second, nil
			}
			return current(), 0, nil
		}})
		if n != 1 {
			t.Fatal(n)
		}
		wait(59 * time.Second)
		if n != 1 {
			t.Fatal(n)
		}
		wait(1 * time.Second)
		if n != 2 {
			t.Fatal(n)
		}
		wait(179 * time.Second)
		if n != 2 {
			t.Fatal(n)
		}
		wait(time.Second)
		if n != 3 {
			t.Fatal(n)
		}
	})
}
func TestRefreshErrors(t *testing.T) {
	for _, test := range []struct {
		err  error
		want string
	}{
		{&url.Error{Op: "Get", URL: feed.URL, Err: context.DeadlineExceeded}, "Refresh timed out."},
		{&url.Error{Op: "Get", URL: feed.URL, Err: errors.New("connection refused")}, "Cannot reach Warframe."},
		{errors.New("invalid data from " + feed.URL), "Could not refresh mission data."},
	} {
		synctest.Test(t, func(t *testing.T) {
			c := launch(t, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
				return feed.Snapshot{}, 0, test.err
			}})
			if got := c.View().FeedError; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		c := launch(t, Hooks{Fetch: func(ctx context.Context) (feed.Snapshot, time.Duration, error) {
			n++
			if n <= 2 || n == 4 {
				return feed.Snapshot{}, 0, errors.New("offline")
			}
			return current(active("a", -time.Second)), 0, nil
		}})
		if c.View().FeedError == "" || !c.View().LastSuccess.IsZero() {
			t.Fatal(c.View())
		}
		wait(179 * time.Second)
		if n != 2 {
			t.Fatal(n)
		}
		wait(time.Second)
		if c.View().FeedError != "" {
			t.Fatal(c.View())
		}
		wait(time.Minute)
		v := c.View()
		if v.FeedError == "" || v.LastSuccess.IsZero() || len(v.Active) != 1 {
			t.Fatal(v)
		}
		wait(time.Minute)
		if c.View().FeedError != "" {
			t.Fatal(c.View())
		}
	})
}
func TestEdits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var saved []fissure.Watch
		c := launch(t, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
			return current(active("a", -time.Second)), 0, nil
		}, Save: func(w fissure.Watch, _ bool) error {
			saved = append(saved, w)
			if len(saved) == 2 {
				return errors.New("locked")
			}
			return nil
		}})
		w := fissure.Defaults()
		if err := c.Change(w); err != nil {
			t.Fatal(err)
		}
		w[fissure.Normal] = fissure.Selection{Nodes: []string{}, Missions: []string{}}
		if err := c.Change(w); err == nil {
			t.Fatal("lost save error")
		}
		if c.View().SettingsError == "" || len(c.View().Active) != 0 || len(saved[0][fissure.Normal].Nodes) != 3 {
			t.Fatal(c.View())
		}
		if err := c.Change(w); err != nil || len(saved) != 3 || c.View().SettingsError != "" {
			t.Fatal(err, c.View())
		}
	})
}
func TestLoadFault(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		writes := 0
		c := New(nil, true, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) { return current(), 0, nil }, Save: func(fissure.Watch, bool) error { writes++; return nil }})
		c.BlockSave(errors.New("invalid data"))
		go c.Run(t.Context())
		synctest.Wait()
		if c.View().SettingsError == "" {
			t.Fatal(c.View())
		}
		if c.Change(fissure.Defaults()) == nil || writes != 0 {
			t.Fatal(writes)
		}
	})
}
func TestBoundaryDuringSave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sends := 0
		c := launch(t, Hooks{
			Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
				return current(active("a", time.Second)), 0, nil
			},
			Save:   func(fissure.Watch, bool) error { time.Sleep(2 * time.Second); return nil },
			Notify: func(fissure.Event, func() bool) error { sends++; return nil },
		})
		if err := c.Change(fissure.Defaults()); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if sends != 1 {
			t.Fatal("missed activation during save", sends)
		}
	})
}
func TestMutedMatchesStaySilent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var alerts []string
		future := active("timer", 30*time.Second)
		muted := active("refresh", 45*time.Second)
		next := active("next", 90*time.Second)
		start := time.Now()
		c := launch(t, Hooks{
			Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
				if time.Now().Equal(start) {
					return current(future), 0, nil
				}
				return current(future, muted, next), 0, nil
			},
			Notify: func(e fissure.Event, valid func() bool) error {
				alerts = append(alerts, e.ID)
				return nil
			},
		})
		if err := c.ToggleNotifications(); err != nil {
			t.Fatal(err)
		}
		wait(time.Minute)
		if len(c.View().Active) == 0 || len(alerts) != 0 {
			t.Fatal("muting should keep tracking without alerts", c.View(), alerts)
		}
		if err := c.ToggleNotifications(); err != nil {
			t.Fatal(err)
		}
		wait(time.Minute)
		if len(alerts) != 1 || alerts[0] != "next" {
			t.Fatal("expected only the new activation", alerts)
		}
	})
}
func TestNotificationBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sends := 0
		c := launch(t, Hooks{
			Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
				return current(active("a", time.Second), active("b", time.Second), active("c", 4*time.Second)), 0, nil
			},
			Notify: func(fissure.Event, func() bool) error {
				sends++
				if sends == 1 {
					return errors.New("toast failed")
				}
				return nil
			},
		})
		wait(time.Second)
		if sends != 2 || c.View().NotificationError == "" {
			t.Fatal("failure lost", sends)
		}
		wait(3 * time.Second)
		if c.View().NotificationError != "" {
			t.Fatal("old failure")
		}
	})
}
func TestNotificationRegistration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(fissure.Defaults(), true, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) { return current(), 0, nil }})
		c.NotificationSetup(errors.New("registration denied"))
		go c.Run(t.Context())
		synctest.Wait()
		if c.View().NotificationError != "registration denied" {
			t.Fatal("initial view lost setup error")
		}
	})
}
