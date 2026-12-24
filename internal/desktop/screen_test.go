package desktop

import (
	"slices"
	"strings"
	"testing"
	"time"

	"voidfissures/internal/fissure"
	"voidfissures/internal/tracker"
)

func testScreen(t *testing.T) *screen {
	t.Helper()
	catalog, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	s := newScreen(catalog)
	s.update(tracker.View{Watch: fissure.Defaults()})
	return s
}

func TestFilterCatalog(t *testing.T) {
	s := testScreen(t)
	if len(s.rows[0]) != 4 || len(s.rows[1]) != 7 {
		t.Fatal("initial watch", s.rows)
	}
	for i, id := range []string{"Alchemy", "Disruption", "Void Cascade", "Defense"} {
		if s.rows[0][i].id != id {
			t.Fatal(s.rows[0])
		}
	}
	for i, id := range []string{"SolNode408", "SolNode405", "SolNode409", "CrewBattleNode515", "CrewBattleNode521", "CrewBattleNode531", "CrewBattleNode542"} {
		if s.rows[1][i].id != id {
			t.Fatal(s.rows[1])
		}
	}
	for term, id := range map[string]string{"FENTON’S": "CrewBattleNode531", "fenton's": "CrewBattleNode531", " zariman ": "SolNode232", "tuvul commons": "SolNode232"} {
		s.search(term)
		if !slices.ContainsFunc(s.rows[1], func(r filterRow) bool { return r.id == id }) {
			t.Error(term, s.rows[1])
		}
	}
	s.search("survival")
	if len(s.rows[0]) != 1 || s.rows[0][0].modes != [3]bool{true, true, true} {
		t.Fatal(s.rows[0])
	}
	s.search("no such planet")
	if len(s.rows[0])+len(s.rows[1]) != 0 {
		t.Fatal("unrelated matches")
	}
}

func TestFissureFiltersByMode(t *testing.T) {
	s := testScreen(t)
	s.expanded[0] = true
	s.search("")
	both := []string{
		"Alchemy", "Assault", "Convoy", "Defense", "Disruption", "Excavation", "Extermination",
		"Harvest", "Hive", "Interception", "Mobile Defense", "Rescue", "Sabotage", "Spy",
		"Survival", "Void Cascade", "Void Flood",
	}
	for col, want := range [][]string{
		slices.Concat(both, []string{"Capture"}),
		both,
		{"Extermination", "Skirmish", "Spy", "Survival", "Volatile"},
	} {
		var got []string
		for _, row := range s.rows[0] {
			if row.modes[col] {
				got = append(got, row.name)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s filters: got %v, want %v", modeNames[col], got, want)
		}
	}
}

func TestIneligibleSavedFilters(t *testing.T) {
	s := testScreen(t)
	s.update(tracker.View{Watch: fissure.Watch{
		fissure.SteelPath:  {Missions: []string{"The Perita Rebellion", "Capture"}, Nodes: []string{"TauNode154", "SolNode908", "ClanNode23"}},
		fissure.VoidStorms: {Nodes: []string{"CrewBattleNode510"}},
	}})
	if len(s.rows[0]) != 4 || len(s.rows[1]) != 7 {
		t.Fatal("unavailable selections appeared in collapsed filters", s.rows)
	}
	for _, query := range []string{"perita rebellion", "silica", "arva vector", "orphix", "mirror defense"} {
		s.search(query)
		if len(s.rows[0])+len(s.rows[1]) != 0 {
			t.Errorf("unexpected matches for %q: %v", query, s.rows)
		}
	}
	s.search("perita")
	if len(s.rows[1]) != 2 || s.rows[1][0].name != "Basalt" || s.rows[1][1].name != "Coral" {
		t.Fatal(s.rows[1])
	}
	s.search("stribog")
	if len(s.rows[1]) != 1 || s.rows[1][0].mission != "Sabotage" {
		t.Fatal(s.rows[1])
	}
}

func TestFissureNodeSearch(t *testing.T) {
	s := testScreen(t)
	for _, name := range []string{
		"Gian Point", "Ruse War Field", "Ganalen's Grave", "Rya", "Vesper", "Phithale", "Tikoloshe",
		"Montes", "Erpo", "Syrtis", "Galilea", "Pandora", "Caelus", "Salacia", "Kepler", "Desdemona",
		"Gabii", "Seimeni", "Hieracon", "Ur",
	} {
		s.search(name)
		if slices.ContainsFunc(s.rows[1], func(r filterRow) bool { return r.name == name }) {
			t.Errorf("unavailable node %q still listed", name)
		}
	}
	for region, want := range map[string][]string{
		"Lua":     {"Circulus", "Yuvarium"},
		"Zariman": {"Everview Arc", "Tuvul Commons"},
		"Deimos":  {"Cambire", "Persto"},
		"Mercury": {},
		"Uranus":  {"Stephano", "Umbriel"},
	} {
		s.search(region)
		var got []string
		for _, row := range s.rows[1] {
			got = append(got, row.name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s nodes: got %v, want %v", region, got, want)
		}
	}
}

func TestNodeCoverage(t *testing.T) {
	s := testScreen(t)
	s.search("tuvul")
	row := s.rows[1][0]
	if row.mission != "Void Cascade" || s.viaMission(row) != [3]bool{true, true, false} {
		t.Fatal("missing coverage", row, s.viaMission(row))
	}
	w, ok := s.toggle(action{cell, 1, 0, 0})
	if !ok {
		t.Fatal("cannot watch an indirectly covered node")
	}
	s.update(tracker.View{Watch: w})
	if !s.checked(1, row, 0) || s.viaMission(row) != [3]bool{false, true, false} {
		t.Fatal("direct selection should take precedence only on Normal")
	}
	s.search("void cascade")
	w, _ = s.toggle(action{cell, 0, 0, 1})
	s.update(tracker.View{Watch: w})
	if !s.checked(1, row, 0) || s.viaMission(row) != [3]bool{} {
		t.Fatal("removing the type changed the direct selection or left stale coverage")
	}
	s.search("tuvul")
	w, _ = s.toggle(action{cell, 1, 0, 0})
	s.update(tracker.View{Watch: w})
	if s.checked(1, row, 0) || s.viaMission(row) != [3]bool{true, false, false} {
		t.Fatal("removing the direct watch should reveal the remaining type")
	}
	s.search("")
	if len(s.rows[1]) != 7 {
		t.Fatal("implicit matches expanded the saved node list")
	}
}

func TestStormCoverage(t *testing.T) {
	s := testScreen(t)
	s.search("survival")
	for col := range modes {
		w, ok := s.toggle(action{cell, 0, 0, col})
		if !ok {
			t.Fatal("survival missing", col)
		}
		s.update(tracker.View{Watch: w})
	}
	s.search("Fenton")
	w, _ := s.toggle(action{cell, 1, 0, 2})
	s.update(tracker.View{Watch: w})
	if got := s.viaMission(s.rows[1][0]); got != [3]bool{false, false, true} {
		t.Fatal("wrong Storm coverage", got)
	}
}

func TestNativeEdits(t *testing.T) {
	s := testScreen(t)
	original := s.view.Watch
	if _, ok := s.toggle(action{kind: requiemToggle, col: 2}); ok {
		t.Fatal("Requiem enabled for storms")
	}
	if _, ok := s.toggle(action{cell, 1, 0, 2}); ok {
		t.Fatal("ordinary node enabled for storms")
	}
	if _, ok := s.toggle(action{cell, 1, 6, 0}); ok {
		t.Fatal("Railjack enabled for normal")
	}
	if _, ok := s.toggle(action{cell, 0, 0, 2}); ok {
		t.Fatal("alchemy enabled for storms")
	}
	w, ok := s.toggle(action{cell, 0, 3, 1})
	if !ok || !slices.Contains(w[fissure.SteelPath].Missions, "Defense") || slices.Contains(w[fissure.Normal].Missions, "Defense") || slices.Contains(original[fissure.SteelPath].Missions, "Defense") {
		t.Fatal(w, original)
	}
	s.update(tracker.View{Watch: w})
	s.search("Tuvul")
	w, ok = s.toggle(action{cell, 1, 0, 0})
	if !ok || !slices.Contains(w[fissure.Normal].Nodes, "SolNode232") || !slices.Contains(w[fissure.SteelPath].Missions, "Defense") {
		t.Fatal(w)
	}
	s.update(tracker.View{Watch: w})
	s.search("")
	if len(s.rows[1]) != 8 {
		t.Fatal("extra selection lost")
	}
	w, ok = s.toggle(action{cell, 1, 7, 0})
	if !ok || slices.Contains(w[fissure.Normal].Nodes, "SolNode232") {
		t.Fatal(w)
	}
}

func TestActiveColumns(t *testing.T) {
	now := time.Unix(100, 0)
	s := testScreen(t)
	s.update(tracker.View{Watch: fissure.Defaults(), Active: []fissure.Event{
		{ID: "one", Mode: fissure.Normal, End: now.Add(time.Hour)},
		{ID: "two", Mode: fissure.SteelPath, End: now.Add(time.Second)},
		{ID: "three", Mode: fissure.VoidStorms, End: now.Add(500 * time.Millisecond)},
		{ID: "expired", Mode: fissure.Normal, End: now},
	}})
	s.refresh(now)
	if s.total() != 3 || s.active[0][0].ID != "one" || s.active[1][0].ID != "two" || s.active[2][0].ID != "three" {
		t.Fatal(s.active)
	}
	s.refresh(now.Add(time.Second))
	if s.total() != 1 {
		t.Fatal(s.active)
	}
	if !s.missionsTicking() {
		t.Fatal("countdown stopped")
	}
	s.filters = true
	if s.missionsTicking() {
		t.Fatal("countdown during filters")
	}
	s.filters = false
	s.view.Paused = true
	if s.missionsTicking() {
		t.Fatal("mission countdown while suspended")
	}
	for d, want := range map[time.Duration]string{time.Second / 2: "00:01", 599 * time.Second: "09:59", 3601 * time.Second: "1:00:01", 0: ""} {
		if got := countdown(d); got != want {
			t.Error(d, got)
		}
	}
}
func TestArbitrationCountdown(t *testing.T) {
	s := testScreen(t)
	s.prefs.MinArbitrationRank = 4
	at := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	for _, filters := range []bool{false, true} {
		s.filters = filters
		before := at.Add(-time.Millisecond)
		mission, rank, remaining := s.arbitration(before)
		if rank != "" || remaining != "00:01" || (!filters && mission != "") || (filters && mission != "Below minimum") {
			t.Fatal("filtered Arbitration lost its timer or leaked details", mission, rank, remaining)
		}
		mission, rank, remaining = s.arbitration(at)
		if mission != "Defense" || rank != "A" || remaining != "1:00:00" {
			t.Fatal("wrong rotation at the hour", mission, rank, remaining)
		}
		if _, _, remaining = s.arbitration(at.Add(time.Second)); remaining != "59:59" {
			t.Fatal("countdown did not advance", remaining)
		}
	}
	if _, _, remaining := s.arbitration(time.Time{}); remaining != "" {
		t.Fatal("countdown outside the schedule", remaining)
	}
}

func TestRefreshWarning(t *testing.T) {
	v := tracker.View{FeedError: "Refresh timed out.", LastSuccess: time.Date(2026, 12, 22, 14, 23, 1, 0, time.Local)}
	if got := warnings(v); !slices.Equal(got, []string{"Last updated 14:23:01 · Refresh timed out. Retrying automatically."}) {
		t.Fatal(got)
	}
	v.Paused = true
	if strings.Contains(warnings(v)[0], "Retrying") {
		t.Fatal("retry promised while paused")
	}
	v.FeedError = ""
	if len(warnings(v)) != 0 {
		t.Fatal("stale warning")
	}
}

func TestNativeWarnings(t *testing.T) {
	for _, test := range []struct {
		v    tracker.View
		want string
	}{
		{tracker.View{Loading: true}, "Checking…"},
		{tracker.View{Paused: true}, "Tracking paused"},
		{tracker.View{FeedError: "offline"}, "Data unavailable"},
		{tracker.View{}, "No active matches"},
	} {
		if emptyLabel(test.v) != test.want {
			t.Error(test.v)
		}
	}
	if len(warnings(tracker.View{FeedError: "network", SettingsError: "file", NotificationError: "Windows"})) != 3 || len(warnings(tracker.View{})) != 0 {
		t.Fatal("missing or spurious warnings")
	}
}
