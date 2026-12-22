package tracker

import (
	"errors"
	"strings"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
)

type State struct {
	watch                   fissure.Watch
	events                  map[string]fissure.Event
	seen                    map[string]time.Time
	cutoff                  map[fissure.Mode]time.Time
	last, baseline, checked time.Time
}

func NewState(w fissure.Watch) *State     { return &State{watch: w, seen: make(map[string]time.Time)} }
func (s *State) SetWatch(w fissure.Watch) { s.watch = w }
func (s *State) Rebase()                  { s.baseline = time.Time{} }
func (s *State) Apply(snap feed.Snapshot, now time.Time) ([]fissure.Event, error) {
	if snap.At.IsZero() || snap.At.Before(s.last) {
		return nil, errors.New("outdated worldstate")
	}
	if s.baseline.IsZero() {
		s.baseline = now
	}
	if s.cutoff == nil {
		s.cutoff = make(map[fissure.Mode]time.Time)
	}
	previous := s.events
	s.events = make(map[string]fissure.Event, len(snap.Events))
	for id, e := range previous {
		if snap.Incomplete[e.Mode] && e.End.After(now) {
			s.events[id] = e
		}
	}
	for _, e := range snap.Events {
		if e.End.After(now) {
			s.events[e.ID] = e
		}
	}
	out := s.Tick(now)
	s.last = snap.At
	at := snap.At
	if at.After(now) {
		at = now
	}
	for _, mode := range []fissure.Mode{fissure.Normal, fissure.SteelPath, fissure.VoidStorms} {
		if !snap.Incomplete[mode] {
			s.cutoff[mode] = at
		}
	}
	return out, nil
}
func (s *State) Tick(now time.Time) []fissure.Event {
	if s.baseline.IsZero() {
		return nil
	}
	s.checked = now
	for id, end := range s.seen {
		if !end.After(now) {
			delete(s.seen, id)
		}
	}
	var out []fissure.Event
	for id, e := range s.events {
		if !e.End.After(now) {
			delete(s.events, id)
			continue
		}
		if e.Start.After(now) {
			continue
		}
		_, known := s.seen[id]
		s.seen[id] = e.End
		if !known && e.Start.After(s.baseline) && e.Start.After(s.cutoff[e.Mode]) && s.watch.Matches(e) {
			out = append(out, e)
		}
	}
	fissure.Sort(out)
	return out
}
func (s *State) Active(now time.Time) []fissure.Event {
	type match struct {
		mode                fissure.Mode
		node, mission, tier string
	}
	longest := make(map[match]int)
	rows := make([]fissure.Event, 0)
	for _, e := range s.events {
		if !e.End.After(now) || !s.watch.Matches(e) {
			continue
		}
		if e.Start.After(now) {
			if e.Mode == fissure.VoidStorms {
				rows = append(rows, e)
			}
			continue
		}
		key := match{e.Mode, e.NodeID, e.Mission, e.Tier}
		if i, ok := longest[key]; ok {
			prev := rows[i]
			if e.End.After(prev.End) || e.End.Equal(prev.End) && e.ID < prev.ID {
				rows[i] = e
			}
			continue
		}
		longest[key] = len(rows)
		rows = append(rows, e)
	}
	fissure.Sort(rows)
	return rows
}
func (s *State) nextOmnia(now time.Time) map[fissure.Mode]time.Time {
	next := make(map[fissure.Mode]time.Time, 2)
	for _, e := range s.events {
		if e.Tier != "Omnia" || e.Mode == fissure.VoidStorms || strings.HasPrefix(e.NodeID, "TauNode") {
			continue
		}
		if !e.Start.After(now) && e.End.After(now) && e.End.After(next[e.Mode]) {
			next[e.Mode] = e.End
		}
	}
	const overlap = 4*time.Minute + 30*time.Second
	const tickOffset = 3 * time.Second
	for mode, end := range next {
		next[mode] = end.Add(-overlap - tickOffset).Round(time.Minute).Add(tickOffset)
	}
	return next
}
func (s *State) NextChange(now time.Time) (time.Time, bool) {
	var next time.Time
	for _, e := range s.events {
		boundary := e.End
		if e.Start.After(now) {
			boundary = e.Start
		}
		if boundary.After(now) && (next.IsZero() || boundary.Before(next)) {
			next = boundary
		}
	}
	return next, !next.IsZero()
}
