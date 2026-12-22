package fissure

import "slices"

type Selection struct {
	Missions []string `json:"missions"`
	Nodes    []string `json:"nodes"`
	Requiem  bool     `json:"requiem,omitempty"`
}
type Watch map[Mode]Selection

func Defaults() Watch {
	w := Watch{VoidStorms: {
		Missions: []string{},
		Nodes:    []string{"CrewBattleNode515", "CrewBattleNode521", "CrewBattleNode531", "CrewBattleNode542"},
	}}
	for _, mode := range []Mode{Normal, SteelPath} {
		w[mode] = Selection{
			Missions: []string{"Alchemy", "Disruption", "Void Cascade"},
			Nodes:    []string{"SolNode408", "SolNode405", "SolNode409"},
		}
	}
	return w
}
func (w Watch) Matches(e Event) bool {
	s := w[e.Mode]
	if e.Tier == "Requiem" && e.Mode != VoidStorms && !s.Requiem {
		return false
	}
	return slices.Contains(s.Nodes, e.NodeID) || slices.Contains(s.Missions, e.Mission)
}
func (w Watch) Clone() Watch {
	out := Watch{}
	for k, s := range w {
		s.Missions = slices.Clone(s.Missions)
		s.Nodes = slices.Clone(s.Nodes)
		out[k] = s
	}
	return out
}
