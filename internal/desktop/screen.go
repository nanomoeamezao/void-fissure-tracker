package desktop

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

var modes = [...]fissure.Mode{fissure.Normal, fissure.SteelPath, fissure.VoidStorms}
var modeNames = [...]string{"Normal", "Steel Path", "Void Storms"}

type filterRow struct {
	id, name, region, mission, text string
	modes                           [3]bool
	rank                            int
}
type screen struct {
	view          tracker.View
	prefs         *settings.Preferences
	catalog       fissure.Catalog
	options, rows [2][]filterRow
	expanded      [2]bool
	query         string
	filters       bool
	active        [3][]fissure.Event
	offset        [3]int
}

func fold(value string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "’", "'"))
}

func filterModes(id string, n fissure.Node) [3]bool {
	if strings.HasPrefix(id, "ClanNode") {
		return [3]bool{}
	}
	switch id {
	case "SolNode71", "SolNode186", "SolNode192",
		"CrewBattleNode505", "CrewBattleNode510", "CrewBattleNode551", "CrewBattleNode552":
		return [3]bool{}
	}
	switch n.Region {
	case "Mercury":
		return [3]bool{}
	case "Uranus", "Lua", "Zariman", "Deimos":
		switch id {
		case "SolNode64", "SolNode122", "SolNode309", "SolNode310", "SolNode230", "SolNode232", "SolNode717", "SolNode718":
			return [3]bool{true, true, false}
		}
		return [3]bool{}
	}
	switch n.Mission {
	case "Extermination", "Spy", "Survival":
		return [3]bool{!n.Railjack, !n.Railjack, n.Railjack}
	case "Skirmish", "Volatile":
		return [3]bool{false, false, n.Railjack}
	case "Capture":
		return [3]bool{!n.Railjack, false, false}
	case "Alchemy", "Assault", "Convoy", "Defense", "Disruption", "Excavation", "Harvest",
		"Hive", "Interception", "Mobile Defense", "Rescue", "Sabotage", "Void Cascade", "Void Flood":
		return [3]bool{!n.Railjack, !n.Railjack, false}
	}
	return [3]bool{}
}

func newScreen(catalog fissure.Catalog) *screen {
	s := &screen{catalog: catalog, prefs: &settings.Preferences{}}
	types := map[string][3]bool{}
	for id, n := range catalog.Nodes {
		available := filterModes(id, n)
		if available == [3]bool{} {
			continue
		}
		s.options[1] = append(s.options[1], filterRow{id: id, name: n.Name, region: n.Region, mission: n.Mission, modes: available})
		a := types[n.Mission]
		for i, ok := range available {
			a[i] = a[i] || ok
		}
		types[n.Mission] = a
	}
	for name, a := range types {
		s.options[0] = append(s.options[0], filterRow{id: name, name: name, modes: a})
	}
	pins := fissure.Defaults()
	for kind, rows := range s.options {
		var priority []string
		for _, m := range modes {
			for _, id := range keys(pins[m], kind) {
				if !slices.Contains(priority, id) {
					priority = append(priority, id)
				}
			}
		}
		if kind == 0 {
			priority = append(priority, "Defense")
		}
		for i := range rows {
			r := &rows[i]
			r.text = fold(r.name + " " + r.region)
			r.rank = slices.Index(priority, r.id)
			if r.rank < 0 {
				r.rank = 1000
			}
		}
		slices.SortFunc(rows, func(a, b filterRow) int {
			return cmp.Or(cmp.Compare(a.rank, b.rank), strings.Compare(a.text, b.text), strings.Compare(a.id, b.id))
		})
	}
	return s
}

func keys(sel fissure.Selection, kind int) []string {
	if kind == 0 {
		return sel.Missions
	}
	return sel.Nodes
}
func (s *screen) checked(kind int, r filterRow, col int) bool {
	return r.modes[col] && slices.Contains(keys(s.view.Watch[modes[col]], kind), r.id)
}

func (s *screen) viaMission(r filterRow) [3]bool {
	var covered [3]bool
	for col, available := range r.modes {
		if available && !s.checked(1, r, col) {
			covered[col] = slices.Contains(s.view.Watch[modes[col]].Missions, r.mission)
		}
	}
	return covered
}

func (s *screen) rebuild() {
	for kind, list := range s.options {
		rows := s.rows[kind][:0]
		for _, r := range list {
			if s.query != "" {
				if !strings.Contains(r.text, s.query) {
					continue
				}
			} else if !s.expanded[kind] && r.rank == 1000 && !s.checked(kind, r, 0) && !s.checked(kind, r, 1) && !s.checked(kind, r, 2) {
				continue
			}
			rows = append(rows, r)
		}
		s.rows[kind] = rows
	}
}
func (s *screen) update(v tracker.View) {
	s.view = v
	s.rebuild()
	s.refresh(time.Now())
}
func (s *screen) search(q string) {
	s.query = fold(q)
	s.offset = [3]int{}
	s.rebuild()
}
func (s *screen) toggle(a action) (fissure.Watch, bool) {
	if a.col < 0 || a.col >= len(modes) {
		return nil, false
	}
	mode := modes[a.col]
	w := s.view.Watch.Clone()
	sel := w[mode]
	if a.kind == requiemToggle {
		if mode == fissure.VoidStorms {
			return nil, false
		}
		sel.Requiem = !sel.Requiem
		w[mode] = sel
		return w, true
	}
	kind, index := a.panel, a.row
	if a.kind != cell || kind < 0 || kind >= len(s.rows) || index < 0 || index >= len(s.rows[kind]) {
		return nil, false
	}
	row := s.rows[kind][index]
	if !row.modes[a.col] {
		return nil, false
	}
	ids := keys(sel, kind)
	if slices.Contains(ids, row.id) {
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == row.id })
	} else {
		ids = append(ids, row.id)
	}
	if kind == 0 {
		sel.Missions = ids
	} else {
		sel.Nodes = ids
	}
	w[mode] = sel
	return w, true
}
func (s *screen) refresh(now time.Time) {
	for i, mode := range modes {
		rows := s.active[i][:0]
		for _, e := range s.view.Active {
			if e.Mode == mode && e.End.After(now) {
				rows = append(rows, e)
			}
		}
		s.active[i] = rows
	}
}
func (s *screen) total() int { return len(s.active[0]) + len(s.active[1]) + len(s.active[2]) }

func (s *screen) arbitration(now time.Time) (mission, rank, remaining string) {
	mission, rank = s.catalog.Arbitration(now)
	if mission == "" {
		return "Unavailable", "", ""
	}
	remaining = countdown(now.Truncate(time.Hour).Add(time.Hour).Sub(now))
	if slices.Index(fissure.ArbitrationRanks[:], rank) < s.prefs.MinArbitrationRank {
		if s.filters {
			return "Below minimum", "", remaining
		}
		return "", "", remaining
	}
	return mission, rank, remaining
}

func (s *screen) missionsTicking() bool {
	return !s.filters && !s.view.Paused && (s.total() > 0 || len(s.view.NextOmnia) > 0)
}
func countdown(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	n := (d + time.Second - 1) / time.Second
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}
func emptyLabel(v tracker.View) string {
	switch {
	case v.Paused:
		return "Tracking paused"
	case v.Loading:
		return "Checking…"
	case v.FeedError != "":
		return "Data unavailable"
	default:
		return "No active matches"
	}
}
func warnings(v tracker.View) []string {
	var lines []string
	if v.FeedError != "" {
		line := v.FeedError
		if !v.Paused {
			line += " Retrying automatically."
		}
		if !v.LastSuccess.IsZero() {
			line = "Last updated " + v.LastSuccess.Local().Format(time.TimeOnly) + " · " + line
		}
		lines = append(lines, line)
	}
	if v.SettingsError != "" {
		lines = append(lines, "Settings changes are in memory only. "+v.SettingsError)
	}
	if v.NotificationError != "" {
		lines = append(lines, "Windows notification failed. "+v.NotificationError)
	}
	return lines
}
