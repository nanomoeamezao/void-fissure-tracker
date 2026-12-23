package fissure

import (
	"strings"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]Node{
		"SolNode232":        {"Tuvul Commons", "Zariman", "Void Cascade", false},
		"CrewBattleNode542": {"Lu-Yan", "Veil", "Survival", true},
		"CrewBattleNode515": {"Luckless Expanse", "Venus", "Survival", true},
		"SolNode718":        {"Cambire", "Deimos", "Alchemy", false},
	} {
		if c.Nodes[id] != want {
			t.Errorf("%s got %+v", id, c.Nodes[id])
		}
	}
	for _, raw := range []string{"MT_ARTIFACT", "MT_DISRUPTION"} {
		if c.Resolve("Unknown", raw).Mission != "Disruption" {
			t.Error(raw)
		}
	}
	for id, n := range c.Nodes {
		if n.Mission == "Relay" {
			t.Errorf("relay %s", id)
		}
	}
}
func TestMissionAliases(t *testing.T) {
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for id, raw := range map[string]string{"SolNode183": "MT_ARENA", "TauNode155": "MT_ENDLESS_CAPTURE"} {
		label := c.Nodes[id].Mission
		w := Watch{Normal: {Missions: []string{label}}}
		reported := c.Resolve(id, raw).Mission
		if label == "" || !w.Matches(Event{Mode: Normal, Mission: reported}) {
			t.Errorf("%s checkbox %q cannot match %q", id, label, reported)
		}
	}
}

func TestArbitration(t *testing.T) {
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ at, mission, rank string }{
		{"2024-10-02T15:59:59Z", "", ""},
		{"2024-10-02T16:00:00Z", "Defense", "C"},
		{"2026-12-23T13:00:00Z", "Mirror Defense", "S"},
		{"2026-12-23T15:00:00Z", "Infested Salvage", "B"},
		{"2026-12-23T16:59:59Z", "Excavation", "F"},
		{"2026-12-23T17:00:00Z", "Defense", "C"},
		{"2026-12-23T21:00:00+03:00", "Defense", "A"},
		{"2026-12-24T17:00:00Z", "Interception", "D"},
		{"2029-10-12T07:59:59Z", "Defense", "B"},
		{"2029-10-12T08:00:00Z", "", ""},
	} {
		t.Run(tt.at, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, tt.at)
			if err != nil {
				t.Fatal(err)
			}
			if mission, rank := c.Arbitration(at); mission != tt.mission || rank != tt.rank {
				t.Fatalf("got %q %q, want %q %q", mission, rank, tt.mission, tt.rank)
			}
		})
	}
	start := time.Date(2024, 10, 2, 16, 0, 0, 0, time.UTC)
	end := time.Date(2029, 10, 12, 8, 0, 0, 0, time.UTC)
	for at := start; at.Before(end); at = at.Add(time.Hour) {
		mission, rank := c.Arbitration(at)
		if mission == "" || mission == "Unknown" || len(rank) != 1 || !strings.Contains("SABCDF", rank) {
			t.Fatalf("invalid Arbitration at %v: %q %q", at, mission, rank)
		}
	}
}
