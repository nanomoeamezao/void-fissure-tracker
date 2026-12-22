package fissure

import (
	"slices"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	w := Defaults()
	for _, m := range []Mode{Normal, SteelPath} {
		if len(w[m].Missions) != 3 || len(w[m].Nodes) != 3 {
			t.Fatal(w)
		}
		for _, x := range []string{"Alchemy", "Disruption", "Void Cascade"} {
			if !w.Matches(Event{Mode: m, Mission: x}) {
				t.Error(m, x)
			}
		}
		for _, id := range []string{"SolNode408", "SolNode405", "SolNode409"} {
			if !w.Matches(Event{Mode: m, NodeID: id}) {
				t.Error(m, id)
			}
		}
	}
	if len(w[VoidStorms].Nodes) != 4 || len(w[VoidStorms].Missions) != 0 {
		t.Fatal(w)
	}
	for _, id := range []string{"CrewBattleNode515", "CrewBattleNode521", "CrewBattleNode531", "CrewBattleNode542"} {
		if !w.Matches(Event{Mode: VoidStorms, NodeID: id}) || w.Matches(Event{Mode: Normal, NodeID: id}) {
			t.Error(id)
		}
	}
}
func TestWatch(t *testing.T) {
	w := Defaults()
	if !w.Matches(Event{Mode: Normal, NodeID: "SolNode408", Mission: "Defense"}) || w.Matches(Event{Mode: Normal, Mission: "Defense"}) {
		t.Fatal(w)
	}
	w[Normal] = Selection{Missions: []string{"Defense"}}
	for _, typ := range []string{"Mobile Defense", "Convoy", "Defense"} {
		if w.Matches(Event{Mode: Normal, Mission: typ}) != (typ == "Defense") || w.Matches(Event{Mode: SteelPath, Mission: typ}) {
			t.Error(typ)
		}
	}
	w[Normal] = Selection{Nodes: []string{"SolNode232"}}
	for _, id := range []string{"SolNode232", "TauNode104"} {
		e := Event{Mode: Normal, NodeID: id, Mission: "Void Cascade"}
		if w.Matches(e) != (id == "SolNode232") || !Defaults().Matches(e) || (Watch{}).Matches(e) {
			t.Error(id)
		}
	}
}
func TestRequiemDefaults(t *testing.T) {
	w := Defaults()
	for _, mode := range []Mode{Normal, SteelPath} {
		for _, tier := range Tiers {
			for _, e := range []Event{
				{Mode: mode, Tier: tier, Mission: "Disruption", Region: "Kuva Fortress"},
				{Mode: mode, Tier: tier, NodeID: "SolNode408"},
			} {
				if w.Matches(e) != (tier != "Requiem") {
					t.Errorf("unexpected match for %+v", e)
				}
			}
		}
	}
	if !w.Matches(Event{Mode: VoidStorms, Tier: "Requiem", NodeID: "CrewBattleNode531"}) {
		t.Fatal("tier filter affected Void Storms")
	}
}

func TestOrder(t *testing.T) {
	var xs []Event
	for i, tier := range []string{"Unknown", "Omnia", "Neo", "Meso", "Lith", "Axi", "Requiem", "Axi"} {
		xs = append(xs, Event{ID: string(rune('a' + i)), Tier: tier, End: time.Unix(int64(10-i), 0)})
	}
	Sort(xs)
	var got []string
	for _, e := range xs {
		got = append(got, e.ID)
	}
	if !slices.Equal(got, []string{"e", "d", "c", "h", "f", "g", "b", "a"}) {
		t.Fatal(got)
	}
}
