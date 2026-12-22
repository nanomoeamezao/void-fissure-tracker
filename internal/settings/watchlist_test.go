package settings

import (
	"bytes"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"voidfissures/internal/fissure"
)

func TestMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "watch.json")
	w, err := Load(p)
	if err != nil || !reflect.DeepEqual(w, fissure.Defaults()) {
		t.Fatal(w, err)
	}
	for k := range w {
		w[k] = fissure.Selection{Missions: []string{}, Nodes: []string{}}
	}
	if err = Save(p, w); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil || !reflect.DeepEqual(w, got) {
		t.Fatal(got, err)
	}
}
func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	w := fissure.Defaults()
	for _, types := range [][]string{{"Defense"}, {}} {
		w[fissure.Normal] = fissure.Selection{Missions: types, Nodes: []string{"z", "SolNode408", "SolNode408"}}
		if err := Save(p, w); err != nil {
			t.Fatal(err)
		}
		got, err := Load(p)
		if err != nil || !reflect.DeepEqual(got[fissure.Normal], fissure.Selection{Missions: types, Nodes: []string{"SolNode408", "z"}}) {
			t.Fatal(got, err)
		}
	}
}
func TestLegacyWatchlistExcludesRequiem(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	data := `{"version":1,"categories":{
		"normal":{"missions":["Defense"],"nodes":[]},
		"steelPath":{"missions":[],"nodes":["SolNode232"]},
		"voidStorms":{"missions":[],"nodes":[]}
	}}`
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	w, err := Load(p)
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

func TestInvalid(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	for _, s := range []string{"{", `{"version":1,"categories":{}}`, `{"version":2}`} {
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil {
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
	if err := Save(p, w); err != nil {
		t.Fatal(err)
	}
	old, _ := os.ReadFile(p)
	path, _ := windows.UTF16PtrFromString(p)
	h, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	w[fissure.Normal] = fissure.Selection{Nodes: []string{}, Missions: []string{}}
	err = Save(p, w)
	windows.CloseHandle(h)
	if err == nil {
		t.Fatal("replaced locked file")
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, old) {
		t.Fatal("lost original")
	}
	if err = Save(p, w); err != nil {
		t.Fatal(err)
	}
}
