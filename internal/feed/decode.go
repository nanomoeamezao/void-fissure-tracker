package feed

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"voidfissures/internal/fissure"
)

type Snapshot struct {
	At         time.Time
	Events     []fissure.Event
	Incomplete map[fissure.Mode]bool
}
type date struct {
	Date struct {
		Millis int64 `json:"$numberLong,string"`
	} `json:"$date"`
}
type record struct {
	ID struct {
		OID string `json:"$oid"`
	} `json:"_id"`
	Node, MissionType, Modifier, ActiveMissionTier string
	Hard                                           bool
	Activation, Expiry                             date
}

func Decode(b []byte, c fissure.Catalog) (Snapshot, error) {
	var ws struct {
		Time                       int64
		ActiveMissions, VoidStorms []json.RawMessage
	}
	if err := json.Unmarshal(b, &ws); err != nil {
		return Snapshot{}, err
	}
	if ws.Time <= 0 || ws.ActiveMissions == nil || ws.VoidStorms == nil || time.Unix(ws.Time, 0).UTC().Year() > 9999 {
		return Snapshot{}, errors.New("incomplete worldstate")
	}
	out := Snapshot{At: time.Unix(ws.Time, 0).UTC(), Incomplete: make(map[fissure.Mode]bool)}
	for i, group := range [][]json.RawMessage{ws.ActiveMissions, ws.VoidStorms} {
		before := len(out.Events)
		for _, raw := range group {
			var r record
			if json.Unmarshal(raw, &r) != nil || r.ID.OID == "" || r.Node == "" {
				continue
			}
			start, end := r.Activation.Date.Millis, r.Expiry.Date.Millis
			if start <= 0 || end <= start || time.UnixMilli(end).UTC().Year() > 9999 {
				continue
			}
			mode, tier := fissure.Normal, r.Modifier
			if i == 1 {
				mode, tier = fissure.VoidStorms, r.ActiveMissionTier
				r.MissionType = ""
			} else if r.Hard {
				mode = fissure.SteelPath
			}
			if num, err := strconv.Atoi(strings.TrimPrefix(tier, "VoidT")); err == nil && num > 0 && num <= len(fissure.Tiers) {
				tier = fissure.Tiers[num-1]
			} else if tier == "" {
				tier = "Unknown"
			}
			n := c.Resolve(r.Node, r.MissionType)
			out.Events = append(out.Events, fissure.Event{ID: r.ID.OID, NodeID: r.Node, Node: n.Name, Region: n.Region, Mission: n.Mission, Tier: tier, Mode: mode, Start: time.UnixMilli(start).UTC(), End: time.UnixMilli(end).UTC()})
		}
		if len(group) != len(out.Events)-before {
			if i == 1 {
				out.Incomplete[fissure.VoidStorms] = true
			} else {
				out.Incomplete[fissure.Normal] = true
				out.Incomplete[fissure.SteelPath] = true
			}
		}
	}
	if len(out.Events) == 0 && len(out.Incomplete) > 0 {
		return Snapshot{}, errors.New("unreadable mission records")
	}
	return out, nil
}
