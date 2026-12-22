package fissure

import "testing"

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
