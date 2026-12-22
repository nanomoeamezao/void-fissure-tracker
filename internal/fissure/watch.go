package fissure

import "slices"

type Selection struct {
	Missions []string `json:"missions"`
	Nodes    []string `json:"nodes"`
}
type Watch map[Mode]Selection

func Defaults() Watch {
	w := Watch{VoidStorms: {[]string{}, []string{"CrewBattleNode515", "CrewBattleNode521", "CrewBattleNode531", "CrewBattleNode542"}}}
	for _, mode := range []Mode{Normal, SteelPath} {
		w[mode] = Selection{[]string{"Alchemy", "Disruption", "Void Cascade"}, []string{"SolNode408", "SolNode405", "SolNode409"}}
	}
	return w
}
func (w Watch) Matches(e Event) bool {
	s := w[e.Mode]
	return slices.Contains(s.Nodes, e.NodeID) || slices.Contains(s.Missions, e.Mission)
}
func (w Watch) Clone() Watch {
	out := Watch{}
	for k, s := range w {
		out[k] = Selection{slices.Clone(s.Missions), slices.Clone(s.Nodes)}
	}
	return out
}
