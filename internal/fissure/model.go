package fissure

import (
	"cmp"
	"slices"
	"time"
)

type Mode string

const (
	Normal     Mode = "normal"
	SteelPath  Mode = "steelPath"
	VoidStorms Mode = "voidStorms"
)

type Event struct {
	ID      string    `json:"id"`
	NodeID  string    `json:"nodeId"`
	Node    string    `json:"node"`
	Region  string    `json:"region"`
	Mission string    `json:"mission"`
	Tier    string    `json:"tier"`
	Mode    Mode      `json:"mode"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
}

var Tiers = []string{"Lith", "Meso", "Neo", "Axi", "Requiem", "Omnia"}

func rank(tier string) int {
	if i := slices.Index(Tiers, tier); i >= 0 {
		return i
	}
	return len(Tiers)
}
func Sort(events []Event) {
	slices.SortFunc(events, func(a, b Event) int {
		return cmp.Or(cmp.Compare(rank(a.Tier), rank(b.Tier)), a.End.Compare(b.End), cmp.Compare(a.ID, b.ID))
	})
}
