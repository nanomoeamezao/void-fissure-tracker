package tracker

import (
	"slices"
	"testing"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
)

func at(n int) time.Time { return time.Unix(int64(n), 0).UTC() }
func mission(id string, start int) fissure.Event {
	return fissure.Event{ID: id, NodeID: "SolNode408", Mission: "Defense", Mode: fissure.Normal, Start: at(start), End: at(100)}
}
func apply(t *testing.T, s *State, n int, events ...fissure.Event) []fissure.Event {
	t.Helper()
	a, err := s.Apply(feed.Snapshot{At: at(n), Events: events}, at(n))
	if err != nil {
		t.Fatal(err)
	}
	return a
}
func ids(t *testing.T, rows []fissure.Event, want ...string) {
	t.Helper()
	var got []string
	for _, r := range rows {
		got = append(got, r.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
func TestBaseline(t *testing.T) {
	w := fissure.Defaults()
	w[fissure.Normal] = fissure.Selection{Nodes: []string{"SolNode408"}, Missions: []string{"Defense"}}
	s := NewState(w)
	a, b := mission("a", 1), mission("b", 25)
	ids(t, apply(t, s, 10, a))
	ids(t, s.Active(at(10)), "a")
	ids(t, apply(t, s, 20, a))
	ids(t, apply(t, s, 30, a, b, b), "b")
	ids(t, s.Active(at(30)), "a")
	ids(t, apply(t, s, 31, b, a))
	ids(t, s.Active(at(31)), "a")
}
func TestEdit(t *testing.T) {
	s := NewState(nil)
	a := mission("a", 5)
	a.Tier = "Neo"
	apply(t, s, 10)
	ids(t, apply(t, s, 20, mission("b", 15), a))
	s.SetWatch(fissure.Defaults())
	ids(t, s.Active(at(20)), "a", "b")
	ids(t, s.Tick(at(21)))
	apply(t, s, 25)
	ids(t, s.Active(at(25)))
	ids(t, apply(t, s, 30, a))
}
func TestRequiemFilterEdits(t *testing.T) {
	w := fissure.Defaults()
	s := NewState(w)
	apply(t, s, 10)
	regular, normal, steel := mission("regular", 15), mission("normal", 15), mission("steel", 15)
	regular.Tier = "Neo"
	normal.Tier, steel.Tier, steel.Mode = "Requiem", "Requiem", fissure.SteelPath
	ids(t, apply(t, s, 20, regular, normal, steel), "regular")
	ids(t, s.Active(at(20)), "regular")

	next := w.Clone()
	next[fissure.SteelPath] = fissure.Selection{Missions: []string{"Defense"}, Requiem: true}
	s.SetWatch(next)
	ids(t, s.Active(at(21)), "regular", "steel")
	ids(t, s.Tick(at(21)))
	newSteel, newNormal, unwatched := steel, normal, steel
	newSteel.ID, newSteel.Start = "newSteel", at(25)
	newNormal.ID, newNormal.Start = "newNormal", at(25)
	newNormal.Mission = "Survival"
	unwatched.ID, unwatched.Start, unwatched.Mission = "other", at(25), "Capture"
	ids(t, apply(t, s, 30, regular, normal, steel, newNormal, newSteel, unwatched), "newSteel")

	next = w.Clone()
	next[fissure.Normal] = fissure.Selection{Nodes: []string{normal.NodeID}, Requiem: true}
	s.SetWatch(next)
	ids(t, s.Active(at(31)), "regular", "newNormal", "normal")
	ids(t, s.Tick(at(31)))
}

func TestBoundary(t *testing.T) {
	s := NewState(fissure.Defaults())
	a := mission("a", 20)
	apply(t, s, 10, a)
	ids(t, s.Active(at(19)))
	if next, ok := s.NextChange(at(10)); !ok || !next.Equal(at(20)) {
		t.Fatal(next)
	}
	ids(t, s.Tick(at(20)), "a")
	ids(t, s.Tick(at(21)))
	ids(t, s.Active(at(99)), "a")
	ids(t, s.Active(at(100)))
	ids(t, s.Tick(at(100)))
}
func TestOmniaFiltersOnCoralAndFornax(t *testing.T) {
	catalog, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	snap, err := feed.Decode([]byte(`{"Time":10,"ActiveMissions":[
		{"_id":{"$oid":"coral"},"Node":"TauNode155","MissionType":"MT_DEFENSE","Modifier":"VoidT6",
		 "Activation":{"$date":{"$numberLong":"1000"}},"Expiry":{"$date":{"$numberLong":"60000"}}},
		{"_id":{"$oid":"fornax"},"Node":"TauNode124","MissionType":"MT_SURVIVAL","Modifier":"VoidT6","Hard":true,
		 "Activation":{"$date":{"$numberLong":"1000"}},"Expiry":{"$date":{"$numberLong":"70000"}}}
	],"VoidStorms":[]}`), catalog)
	if err != nil {
		t.Fatal(err)
	}
	s := NewState(fissure.Watch{
		fissure.Normal:    {Missions: []string{"Harvest"}},
		fissure.SteelPath: {Missions: []string{"Survival"}},
	})
	if _, err := s.Apply(snap, snap.At); err != nil {
		t.Fatal(err)
	}
	ids(t, s.Active(snap.At), "coral", "fornax")
	s.SetWatch(fissure.Watch{
		fissure.Normal:    {Missions: []string{"Defense"}},
		fissure.SteelPath: {Nodes: []string{"TauNode124"}},
	})
	ids(t, s.Active(snap.At), "fornax")
}

func TestActiveOverlap(t *testing.T) {
	s := NewState(fissure.Defaults())
	first := fissure.Event{ID: "first", Mode: fissure.Normal, NodeID: "TauNode104", Mission: "Void Cascade", Tier: "Omnia", Start: at(1), End: at(70)}
	next, steel, other, tier := first, first, first, first
	next.ID, next.Start, next.End = "next", at(60), at(90)
	steel.ID, steel.Mode = "steel", fissure.SteelPath
	other.ID, other.NodeID = "other", "SolNode232"
	tier.ID, tier.Tier = "tier", "Axi"

	apply(t, s, 50, first, next, steel, other, tier)
	ids(t, s.Active(at(59)), "tier", "first", "other", "steel")
	ids(t, s.Tick(at(60)), "next")
	ids(t, s.Active(at(60)), "tier", "other", "steel", "next")
	ids(t, s.Active(at(70)), "next")
	ids(t, s.Active(at(90)))
}
func TestEarlyVoidStorm(t *testing.T) {
	storm := fissure.Event{ID: "storm", NodeID: "CrewBattleNode531", Mission: "Survival", Mode: fissure.VoidStorms, Start: at(20), End: at(100)}
	other := storm
	other.ID, other.NodeID, other.Mission = "other", "CrewBattleNode509", "Skirmish"
	s := NewState(fissure.Defaults())
	ids(t, apply(t, s, 10, storm, other, mission("normal", 30)))
	ids(t, s.Active(at(10)), "storm")
	s.SetWatch(nil)
	ids(t, s.Active(at(11)))
	s.SetWatch(fissure.Watch{fissure.VoidStorms: {Missions: []string{"Survival"}}})
	ids(t, s.Active(at(19)), "storm")
	ids(t, s.Tick(at(19)))
	ids(t, s.Tick(at(20)), "storm")
	ids(t, s.Active(at(20)), "storm")
	ids(t, s.Tick(at(21)))
	ids(t, s.Active(at(100)))
}
func TestUpcomingStormDoesNotHideActiveStorm(t *testing.T) {
	s := NewState(fissure.Defaults())
	active := fissure.Event{ID: "active", Mode: fissure.VoidStorms, NodeID: "CrewBattleNode531", Mission: "Survival", Tier: "Neo", Start: at(1), End: at(30)}
	upcoming := active
	upcoming.ID, upcoming.Start, upcoming.End = "upcoming", at(20), at(90)
	apply(t, s, 10, active, upcoming)
	ids(t, s.Active(at(19)), "active", "upcoming")
	ids(t, s.Active(at(20)), "upcoming")
}
func TestOutage(t *testing.T) {
	s := NewState(fissure.Defaults())
	apply(t, s, 10)
	expired := mission("z", 21)
	expired.End = at(48)
	ids(t, apply(t, s, 50, mission("late", 8), mission("fresh", 11), expired), "fresh")
}
func TestStale(t *testing.T) {
	s := NewState(fissure.Defaults())
	a := mission("a", 1)
	apply(t, s, 10, a)
	ids(t, apply(t, s, 10, a))
	if _, err := s.Apply(feed.Snapshot{At: at(5)}, at(55)); err == nil {
		t.Fatal("stale")
	}
	ids(t, s.Active(at(55)), "a")
	ids(t, s.Active(at(101)))
}
func TestCollectionRecovery(t *testing.T) {
	s := NewState(fissure.Defaults())
	storm := func(id string, start int) fissure.Event {
		e := mission(id, start)
		e.Mode = fissure.VoidStorms
		e.NodeID = "CrewBattleNode531"
		return e
	}
	old := storm("a", 2)
	old.Tier = "Lith"
	apply(t, s, 10, old)
	rows, err := s.Apply(feed.Snapshot{At: at(20), Events: []fissure.Event{mission("b", 15)}, Incomplete: map[fissure.Mode]bool{fissure.VoidStorms: true}}, at(20))
	if err != nil {
		t.Fatal(err)
	}
	ids(t, rows, "b")
	ids(t, s.Active(at(20)), "a", "b")
	ids(t, apply(t, s, 30, old, storm("c", 14), mission("late", 14)), "c")
	ids(t, s.Active(at(30)), "a", "c", "late")
}
func TestActivationBeforeServerClock(t *testing.T) {
	s := NewState(fissure.Defaults())
	if _, err := s.Apply(feed.Snapshot{At: at(15), Events: []fissure.Event{mission("a", 12)}}, at(10)); err != nil {
		t.Fatal(err)
	}
	ids(t, s.Tick(at(12)), "a")
}
func TestRebase(t *testing.T) {
	s := NewState(fissure.Defaults())
	a := mission("a", 1)
	a.Tier = "Neo"
	apply(t, s, 10, a)
	s.Rebase()
	ids(t, s.Tick(at(25)))
	b := mission("b", 15)
	out, err := s.Apply(feed.Snapshot{At: at(19), Events: []fissure.Event{a, b}}, at(25))
	if err != nil {
		t.Fatal(err)
	}
	ids(t, out)
	ids(t, s.Active(at(25)), "a", "b")
	ids(t, apply(t, s, 30, a, b, mission("delayed", 22), mission("new", 29)), "new")
}
