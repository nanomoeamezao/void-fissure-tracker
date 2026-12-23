package tracker

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
)

type Hooks struct {
	SleepCounter func() (uint64, bool)
	Fetch        func(context.Context) (feed.Snapshot, time.Duration, error)
	Save         func(fissure.Watch, bool) error
	Notify       func(fissure.Event, func() bool) error
	Publish      func(View)
}
type View struct {
	Revision             uint64                     `json:"revision"`
	Active               []fissure.Event            `json:"active"`
	NextOmnia            map[fissure.Mode]time.Time `json:"nextOmnia"`
	Watch                fissure.Watch              `json:"watch"`
	LastSuccess          time.Time                  `json:"lastSuccess"`
	Loading              bool                       `json:"loading"`
	Paused               bool                       `json:"paused"`
	FeedError            string                     `json:"feedError"`
	SettingsError        string                     `json:"settingsError"`
	NotificationsEnabled bool                       `json:"notificationsEnabled"`
	NotificationError    string                     `json:"notificationError"`
}
type edit struct {
	w                   fissure.Watch
	toggleNotifications bool
	result              chan error
}
type result struct {
	generation uint64
	snapshot   feed.Snapshot
	delay      time.Duration
	err        error
}
type Controller struct {
	hooks   Hooks
	power   gate
	edits   chan edit
	done    chan struct{}
	mu      sync.RWMutex
	view    View
	blocked error
}

func New(w fissure.Watch, notificationsEnabled bool, hooks Hooks) *Controller {
	return &Controller{
		hooks: hooks, edits: make(chan edit), done: make(chan struct{}),
		power: gate{counter: hooks.SleepCounter, changed: make(chan struct{}, 1)},
		view:  View{Watch: w.Clone(), Active: []fissure.Event{}, Loading: true, NotificationsEnabled: notificationsEnabled},
	}
}
func (c *Controller) BlockSave(err error) { c.blocked = err; c.view.SettingsError = err.Error() }
func (c *Controller) NotificationSetup(err error) {
	if err != nil {
		c.mu.Lock()
		if c.view.NotificationsEnabled {
			c.view.NotificationError = err.Error()
		}
		c.mu.Unlock()
	}
}
func (c *Controller) View() View {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.view
}
func (c *Controller) Change(w fissure.Watch) error {
	return c.change(edit{w: w.Clone()})
}
func (c *Controller) ToggleNotifications() error {
	return c.change(edit{toggleNotifications: true})
}
func (c *Controller) change(e edit) error {
	e.result = make(chan error, 1)
	select {
	case c.edits <- e:
		return <-e.result
	case <-c.done:
		return errors.New("tracker stopped")
	}
}

type session struct {
	c          *Controller
	state      *State
	view       View
	ctx        context.Context
	generation uint64
	due        time.Time
	failures   int
}

func (s *session) reset(ctx context.Context) {
	s.ctx, s.generation, s.view.Paused = s.c.power.session(ctx)
	s.state.Rebase()
	s.failures = 0
	s.due = time.Now()
	s.view.Loading = s.view.LastSuccess.IsZero() && !s.view.Paused
}
func (s *session) publish() {
	s.view.Revision++
	now := time.Now()
	s.view.Active = s.state.Active(now)
	s.view.NextOmnia = nil
	if !s.state.baseline.IsZero() && s.view.FeedError == "" {
		s.view.NextOmnia = s.state.nextOmnia(now)
	}
	c := s.c
	c.mu.Lock()
	c.view = s.view
	c.mu.Unlock()
	if c.hooks.Publish != nil {
		c.hooks.Publish(s.view)
	}
}
func (s *session) change(e edit) {
	if e.toggleNotifications {
		s.view.NotificationsEnabled = !s.view.NotificationsEnabled
		s.view.NotificationError = ""
	} else {
		s.state.SetWatch(e.w)
		s.view.Watch = e.w
	}
	err := s.c.blocked
	if err == nil && s.c.hooks.Save != nil {
		err = s.c.hooks.Save(s.view.Watch, s.view.NotificationsEnabled)
	}
	s.view.SettingsError = ""
	if err != nil {
		s.view.SettingsError = err.Error()
	}
	s.publish()
	e.result <- err
}
func (s *session) send(events []fissure.Event) {
	if !s.view.NotificationsEnabled || s.c.hooks.Notify == nil {
		return
	}
	ctx, epoch := s.ctx, s.generation
	valid := func() bool { return s.c.power.active(epoch, ctx) }
	if len(events) > 0 {
		s.view.NotificationError = ""
	}
	for _, e := range events {
		if !valid() {
			return
		}
		if !e.End.After(time.Now()) {
			continue
		}
		if err := s.c.hooks.Notify(e, valid); err != nil {
			s.view.NotificationError = err.Error()
		}
	}
}
func refreshFailure(err error) string {
	if network, ok := errors.AsType[net.Error](err); ok {
		if network.Timeout() {
			return "Refresh timed out."
		}
		return "Cannot reach Warframe."
	}
	return "Could not refresh mission data."
}

func (s *session) receive(r result) {
	if r.generation != s.generation || !s.c.power.active(r.generation, s.ctx) {
		return
	}
	var candidates []fissure.Event
	now := time.Now()
	if r.err == nil {
		candidates, r.err = s.state.Apply(r.snapshot, now)
	}
	s.view.Loading = false
	delay := time.Minute
	if r.err != nil {
		s.view.FeedError = refreshFailure(r.err)
		delay <<= min(s.failures, 3)
		s.failures++
	} else {
		if len(r.snapshot.Incomplete) > 0 {
			s.view.FeedError = "Incomplete mission data. Some earlier matches are still shown."
		} else {
			s.view.LastSuccess = now
			s.view.FeedError = ""
		}
		s.failures = 0
		s.send(candidates)
	}
	s.due = now.Add(max(delay, r.delay))
	s.publish()
}
func (c *Controller) fetch(ctx context.Context, epoch uint64, out chan<- result) {
	if !c.power.active(epoch, ctx) {
		out <- result{generation: epoch, err: context.Canceled}
		return
	}
	snap, d, err := c.hooks.Fetch(ctx)
	out <- result{epoch, snap, d, err}
}
func (c *Controller) Run(parent context.Context) {
	defer close(c.done)
	root, cancel := context.WithCancel(parent)
	defer cancel()
	v := c.View()
	s := session{c: c, state: NewState(v.Watch), view: v}
	s.reset(root)
	s.publish()
	results := make(chan result, 1)
	busy := false
	for root.Err() == nil {
		if epoch, _ := c.power.status(); epoch != s.generation {
			s.reset(root)
			s.publish()
		}
		var timer *time.Timer
		var tick <-chan time.Time
		if !s.view.Paused && s.ctx.Err() == nil {
			now := time.Now()
			if !busy && !s.due.After(now) {
				busy = true
				go c.fetch(s.ctx, s.generation, results)
			}
			var next time.Time
			if !s.state.baseline.IsZero() {
				next, _ = s.state.NextChange(s.state.checked)
			}
			if !busy && (next.IsZero() || s.due.Before(next)) {
				next = s.due
			}
			if !next.IsZero() {
				timer = time.NewTimer(time.Until(next))
				tick = timer.C
			}
		}
		select {
		case <-root.Done():
		case <-c.power.changed:
		case r := <-results:
			busy = false
			s.receive(r)
		case e := <-c.edits:
			s.change(e)
		case <-tick:
			if c.power.active(s.generation, s.ctx) {
				s.send(s.state.Tick(time.Now()))
				s.publish()
			}
		}
		if timer != nil {
			timer.Stop()
		}
	}
}
