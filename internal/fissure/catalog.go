package fissure

import (
	"encoding/json"
	"errors"
	"strings"
	"voidfissures/internal/assets"
)

type Node struct {
	Name     string `json:"name"`
	Region   string `json:"region"`
	Mission  string `json:"mission"`
	Railjack bool   `json:"railjack"`
}
type Catalog struct {
	Nodes    map[string]Node `json:"nodes"`
	missions map[string]string
}

func LoadCatalog() (Catalog, error) {
	c := Catalog{make(map[string]Node), make(map[string]string)}
	var nodes map[string]struct{ Value, Type string }
	var types map[string]struct{ Value string }
	if err := json.Unmarshal([]byte(assets.Files["data/solNodes.json"]), &nodes); err != nil {
		return c, err
	}
	if err := json.Unmarshal([]byte(assets.Files["data/missionTypes.json"]), &types); err != nil {
		return c, err
	}
	for id, r := range types {
		c.missions[id] = r.Value
	}
	c.missions["MT_ARENA"] = "Arena"
	c.missions["MT_ENDLESS_CAPTURE"] = "Harvest"
	for id, r := range nodes {
		rail := strings.HasPrefix(id, "CrewBattleNode")
		if !rail && !strings.HasPrefix(id, "SolNode") && !strings.HasPrefix(id, "SettlementNode") && !strings.HasPrefix(id, "ClanNode") && !strings.HasPrefix(id, "TauNode") {
			continue
		}
		switch r.Type {
		case "", "Ancient Retribution", "Relay", "Conclave":
			continue
		}
		name, region, _ := strings.Cut(r.Value, " (")
		if id == "CrewBattleNode542" {
			name = "Lu-Yan"
		}
		mission := strings.TrimPrefix(r.Type, "Dark Sector ")
		mission = strings.TrimSuffix(mission, " (Archwing)")
		c.Nodes[id] = Node{name, strings.TrimSuffix(region, ")"), mission, rail}
	}
	if len(c.Nodes) == 0 || len(c.missions) == 0 {
		return c, errors.New("empty catalog")
	}
	return c, nil
}
func (c Catalog) Resolve(id, raw string) Node {
	n, ok := c.Nodes[id]
	if !ok {
		n = Node{Name: id, Mission: "Unknown", Railjack: strings.HasPrefix(id, "CrewBattleNode")}
	}
	if m := c.missions[raw]; m != "" && m != "Unknown" {
		n.Mission = m
	}
	return n
}
