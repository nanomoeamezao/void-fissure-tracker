package settings

import (
	"bytes"
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"voidfissures/internal/fissure"
)

func checkDefaultScale(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || string(fields["scalePercent"]) != "100" {
		t.Fatal("missing numeric scalePercent default", string(data), err)
	}
	return fields
}

func TestMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "config.json")
	w, prefs, err := Load(p)
	if err != nil || prefs.ScalePercent != 100 || prefs.AlwaysOnTop || !prefs.NotificationsEnabled || !reflect.DeepEqual(w, fissure.Defaults()) {
		t.Fatal(w, prefs, err)
	}
	if fields := checkDefaultScale(t, p); string(fields["notificationsEnabled"]) != "true" {
		t.Fatal("notifications must default to on")
	}
	for k := range w {
		w[k] = fissure.Selection{Missions: []string{}, Nodes: []string{}}
	}
	if err = Save(p, w, prefs); err != nil {
		t.Fatal(err)
	}
	got, _, err := Load(p)
	if err != nil || !reflect.DeepEqual(w, got) {
		t.Fatal(got, err)
	}
}
func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	w := fissure.Defaults()
	prefs := Preferences{ScalePercent: 125, AlwaysOnTop: true}
	for _, types := range [][]string{{"Defense"}, {}} {
		w[fissure.Normal] = fissure.Selection{Missions: types, Nodes: []string{"z", "SolNode408", "SolNode408"}}
		if err := Save(p, w, prefs); err != nil {
			t.Fatal(err)
		}
		got, saved, err := Load(p)
		if err != nil || saved != prefs || !reflect.DeepEqual(got[fissure.Normal], fissure.Selection{Missions: types, Nodes: []string{"SolNode408", "z"}}) {
			t.Fatal(got, saved, err)
		}
	}
}
func TestLegacyWatchlistExcludesRequiem(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	data := `{"version":1,"extra":true,"categories":{
		"normal":{"missions":["Defense"],"nodes":[]},
		"steelPath":{"missions":[],"nodes":["SolNode232"]},
		"voidStorms":{"missions":[],"nodes":[]}
	}}`
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	w, prefs, err := Load(p)
	if err != nil || prefs.ScalePercent != 100 || prefs.AlwaysOnTop || !prefs.NotificationsEnabled {
		t.Fatal(prefs, err)
	}
	if fields := checkDefaultScale(t, p); string(fields["extra"]) != "true" {
		t.Fatal("lost unrelated settings")
	}
	w, _, err = Load(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []fissure.Event{{Mode: fissure.Normal, Mission: "Defense"}, {Mode: fissure.SteelPath, NodeID: "SolNode232"}} {
		if !w.Matches(e) {
			t.Fatal("lost saved filter", e)
		}
		e.Tier = "Requiem"
		if w.Matches(e) {
			t.Error("Requiem enabled on upgrade", e.Mode)
		}
	}
}

func TestScaleKeepsFilters(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	for value, want := range map[string]int{"75": 75, "87": 87, "100": 100, "200": 200, "0": 100, "74": 100, "201": 100, "1.5": 100, "null": 100, `"large"`: 100} {
		data := `{"version":1,"notificationsEnabled":false,"scalePercent":` + value + `,"categories":{
			"normal":{"missions":["Defense"],"nodes":[]},
			"steelPath":{"missions":[],"nodes":[]},
			"voidStorms":{"missions":[],"nodes":[]}
		}}`
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		w, prefs, err := Load(p)
		if err != nil || prefs.ScalePercent != want || prefs.NotificationsEnabled || !w.Matches(fissure.Event{Mode: fissure.Normal, Mission: "Defense"}) {
			t.Errorf("scalePercent %s gave %d, watch %v, error %v", value, prefs.ScalePercent, w, err)
		}
		if got, err := os.ReadFile(p); err != nil || string(got) != data {
			t.Errorf("rewrote existing scalePercent %s on startup", value)
		}
	}
}

func TestArbitrationRankDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for _, value := range []string{`"E"`, `"SS"`, `null`, `3`} {
		data := `{"version":1,"scalePercent":80,"minArbitrationRank":` + value + `,"categories":{
			"normal":{"missions":["Defense"],"nodes":[]},
			"steelPath":{"missions":[],"nodes":[]},
			"voidStorms":{"missions":[],"nodes":[]}
		}}`
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		w, prefs, err := Load(path)
		if err != nil || prefs.MinArbitrationRank != 0 || prefs.ScalePercent != 80 || !w.Matches(fissure.Event{Mode: fissure.Normal, Mission: "Defense"}) {
			t.Fatalf("invalid rank %s lost preferences or filters: %+v %v %v", value, prefs, w, err)
		}
	}
}

func TestInvalid(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	for _, s := range []string{"{", `{"version":1,"categories":{}}`, `{"version":2}`} {
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Load(p); err == nil {
			t.Fatal("accepted", s)
		}
		if b, _ := os.ReadFile(p); string(b) != s {
			t.Fatal(string(b))
		}
	}
}
func TestReplace(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	w := fissure.Defaults()
	prefs := Preferences{ScalePercent: 100}
	if err := Save(p, w, prefs); err != nil {
		t.Fatal(err)
	}
	old, _ := os.ReadFile(p)
	path, _ := windows.UTF16PtrFromString(p)
	h, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	w[fissure.Normal] = fissure.Selection{Nodes: []string{}, Missions: []string{}}
	err = Save(p, w, prefs)
	windows.CloseHandle(h)
	if err == nil {
		t.Fatal("replaced locked file")
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, old) {
		t.Fatal("lost original")
	}
	if err = Save(p, w, prefs); err != nil {
		t.Fatal(err)
	}
}
