package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
	"voidfissures/internal/feed"
	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

type localServer struct{ http.Handler }

func (s localServer) RoundTrip(r *http.Request) (*http.Response, error) {
	response := httptest.NewRecorder()
	s.ServeHTTP(response, r)
	return response.Result(), nil
}
func TestEndToEnd(t *testing.T) {
	catalog, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "watchlist.json")
	synctest.Test(t, func(t *testing.T) {
		count := 0
		var alerts []string
		start := time.Now()
		delayed := make(chan struct{})
		fixture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count++
			dt := func(at time.Time) any {
				return map[string]any{"$date": map[string]string{"$numberLong": fmt.Sprint(at.UnixMilli())}}
			}
			event := func(id string, at time.Time) any {
				return map[string]any{"_id": map[string]string{"$oid": id}, "Node": "CrewBattleNode531", "ActiveMissionTier": "VoidT3", "Activation": dt(at), "Expiry": dt(at.Add(time.Hour))}
			}
			rows := []any{event("prior", start.Add(-time.Minute))}
			if count > 1 {
				rows = append(rows, event("new", start.Add(35*time.Second)))
			}
			if count == 4 {
				<-delayed
				rows = append(rows, event("late", start.Add(150*time.Second)))
			}
			if count == 5 {
				rows = append(rows, event("asleep", time.Now().Add(-time.Minute)))
			}
			if count == 6 {
				rows = append(rows, event("rotation", time.Now().Add(-time.Second)))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"Time": time.Now().Unix(), "ActiveMissions": []any{}, "VoidStorms": rows})
		})
		client := feed.Client{URL: feed.URL, HTTP: &http.Client{Transport: localServer{fixture}}, Catalog: catalog}
		c, _ := newController(path, tracker.Hooks{Fetch: client.Fetch, Notify: func(e fissure.Event, valid func() bool) error {
			if !valid() {
				t.Fatal("notification belongs to a stale session")
			}
			alerts = append(alerts, e.ID)
			if e.ID == "new" {
				return errors.New("notification disabled")
			}
			return nil
		}})
		go c.Run(t.Context())
		check := func(fetched int, want string) {
			t.Helper()
			synctest.Wait()
			if count != fetched || fmt.Sprint(alerts) != want {
				t.Fatalf("requests %d alerts %v state %+v", count, alerts, c.View())
			}
		}
		advance := func() { time.Sleep(time.Minute); synctest.Wait() }
		check(1, "[]")
		if len(c.View().Active) != 1 {
			t.Fatal(c.View())
		}
		change := fissure.Defaults()
		change[fissure.VoidStorms] = fissure.Selection{Nodes: []string{"CrewBattleNode531"}, Missions: []string{"Survival"}}
		if err := c.Change(change); err != nil {
			t.Fatal(err)
		}
		check(1, "[]")
		saved, _, err := settings.Load(path)
		if err != nil || len(saved[fissure.VoidStorms].Missions) != 1 {
			t.Fatal(saved, err)
		}
		advance()
		check(2, "[new]")
		if c.View().NotificationError == "" {
			t.Fatal("missing failure")
		}
		advance()
		check(3, "[new]")
		advance()
		check(4, "[new]")
		signal := func(code uintptr) {
			s, ok := powerSignal(0x218, code)
			if !ok {
				t.Fatal(code)
			}
			c.Power(s)
			synctest.Wait()
		}
		signal(4)
		close(delayed)
		signal(18)
		time.Sleep(10 * time.Minute)
		check(4, "[new]")
		signal(7)
		check(5, "[new]")
		advance()
		check(6, "[new rotation]")
	})
}
func TestLiveFeed(t *testing.T) {
	if os.Getenv("VOIDFISSURES_LIVE") != "1" {
		t.Skip("opt-in network check")
	}
	cat, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	c := feed.Client{URL: feed.URL, HTTP: http.DefaultClient, Catalog: cat}
	s, _, err := c.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Events) == 0 {
		t.Fatal("empty live feed")
	}
	for _, e := range s.Events {
		if e.Node == e.NodeID || e.Mission == "Unknown" {
			t.Log("unmapped", e.NodeID, e.Mission)
		}
		if fissure.Defaults().Matches(e) {
			t.Log("watch", e.Mode, e.Node, e.Mission, e.Tier)
		}
	}
	t.Log("live events", len(s.Events), "at", s.At)
}
