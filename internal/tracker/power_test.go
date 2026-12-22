package tracker

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
)

func TestSleep(t *testing.T) {
	for _, stage := range []string{"fetch", "retry", "pending"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n, sends := 0, 0
				cancelled := false
				c := launch(t, Hooks{Fetch: func(ctx context.Context) (feed.Snapshot, time.Duration, error) {
					n++
					switch stage {
					case "fetch":
						<-ctx.Done()
						cancelled = true
					case "retry":
						return feed.Snapshot{}, 0, errors.New("offline")
					}
					return current(active("future", time.Second)), 0, nil
				}, Notify: func(fissure.Event, func() bool) error { sends++; return nil }})
				c.Power(Suspend)
				wait(time.Hour)
				if n != 1 || sends != 0 || !c.View().Paused || (stage == "fetch" && !cancelled) {
					t.Fatal(n, sends, cancelled, c.View())
				}
			})
		})
	}
}
func TestUnattended(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		c := launch(t, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) { n++; return current(), 0, nil }})
		c.Power(AutomaticResume)
		wait(30 * time.Minute)
		if n != 1 || !c.View().Paused {
			t.Fatal(n, c.View())
		}
		c.Power(Unlock)
		synctest.Wait()
		if n != 2 || c.View().Paused {
			t.Fatal(n)
		}
	})
}
func TestReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, sends := 0, 0
		finish := make(chan struct{})
		c := launch(t, Hooks{Fetch: func(ctx context.Context) (feed.Snapshot, time.Duration, error) {
			n++
			if n == 2 {
				<-finish
				return current(active("old", -time.Second)), 0, nil
			}
			if n == 1 {
				return current(), 0, nil
			}
			return current(active("b", -time.Second), active("c", time.Second)), 0, nil
		}, Notify: func(fissure.Event, func() bool) error { sends++; return nil }})
		wait(time.Minute)
		c.Power(Suspend)
		c.Power(AutomaticResume)
		wait(30 * time.Minute)
		c.Power(InteractiveResume)
		c.Power(Unlock)
		c.Power(Open)
		close(finish)
		synctest.Wait()
		if n != 3 || sends != 0 || c.View().Paused {
			t.Fatal(n, sends, c.View())
		}
		ids(t, c.View().Active, "b")
		wait(time.Second)
		if sends != 1 {
			t.Fatal(sends)
		}
	})
}
func TestUnlock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		c := launch(t, Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) { n++; return current(), 0, nil }})
		c.Power(Open)
		c.Power(Unlock)
		synctest.Wait()
		if n != 1 {
			t.Fatal(n)
		}
	})
}
func TestMissedPowerBroadcast(t *testing.T) {
	for _, step := range []string{"response", "activation", "next poll", "interactive", "between notifications"} {
		t.Run(step, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var slept uint64
				calls, sends := 0, 0
				finish := make(chan struct{})
				h := Hooks{Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
					calls++
					if step == "response" && calls == 2 {
						<-finish
						return current(active("delayed", -time.Second)), 0, nil
					}
					if calls == 1 && (step == "activation" || step == "between notifications") {
						return current(active("a", time.Second), active("b", time.Second)), 0, nil
					}
					return current(), 0, nil
				}, Notify: func(fissure.Event, func() bool) error {
					sends++
					if step == "between notifications" {
						slept++
					}
					return nil
				}}
				h.SleepCounter = func() (uint64, bool) { return slept, true }
				c := launch(t, h)
				if step == "response" {
					wait(time.Minute)
				}
				before := calls
				if step != "between notifications" {
					slept++
				}
				if step == "interactive" {
					c.Power(InteractiveResume)
				} else {
					close(finish)
					wait(5 * time.Minute)
					target := 0
					if step == "between notifications" {
						target = 1
					}
					if calls != before || sends != target || !c.View().Paused {
						t.Fatal(calls, sends, c.View())
					}
					c.Power(Open)
				}
				synctest.Wait()
				if calls != before+1 || c.View().Paused {
					t.Fatal("expected one baseline on interactive return", calls, c.View())
				}
			})
		})
	}
}
func TestDelayedHandoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slept uint64
		release, started := make(chan struct{}), make(chan struct{})
		sent := false
		c := launch(t, Hooks{
			SleepCounter: func() (uint64, bool) { return slept, true },
			Fetch: func(context.Context) (feed.Snapshot, time.Duration, error) {
				return current(active("soon", time.Second)), 0, nil
			},
			Notify: func(_ fissure.Event, valid func() bool) error {
				close(started)
				<-release
				sent = valid()
				return nil
			},
		})
		wait(time.Second)
		<-started
		slept++
		close(release)
		synctest.Wait()
		if sent || !c.View().Paused {
			t.Fatal("old notification reached Windows")
		}
	})
}
