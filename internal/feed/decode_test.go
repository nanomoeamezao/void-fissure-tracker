package feed

import (
	"bytes"
	"os"
	"testing"
	"voidfissures/internal/fissure"
)

func fixture(t *testing.T) ([]byte, fissure.Catalog) {
	t.Helper()
	c, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("testdata/worldstate.json")
	if err != nil {
		t.Fatal(err)
	}
	return b, c
}
func TestDecode(t *testing.T) {
	b, c := fixture(t)
	s, err := Decode(b, c)
	if err != nil || len(s.Events) != 3 || s.At.Unix() != 1800000000 {
		t.Fatal(s, err)
	}
	a, h, v := s.Events[0], s.Events[1], s.Events[2]
	if a.Start.UnixMilli() != 1800000000123 || a.End.UnixMilli() != 1800004200123 || a.Mode != fissure.Normal || h.Mode != fissure.SteelPath || h.Tier != "Omnia" {
		t.Fatal(a, h)
	}
	if v.ID != "c" || v.Node != "Fenton's Field" || v.Mode != fissure.VoidStorms || v.Mission != "Survival" || v.Tier != "Neo" {
		t.Fatal(v)
	}
}
func TestDecodeRequiem(t *testing.T) {
	b, c := fixture(t)
	s, err := Decode(bytes.ReplaceAll(b, []byte("VoidT6"), []byte("VoidT5")), c)
	if err != nil || len(s.Events) != 3 {
		t.Fatal(s, err)
	}
	w := fissure.Defaults()
	for _, e := range s.Events[:2] {
		if e.Tier != "Requiem" || w.Matches(e) {
			t.Error("expected excluded Requiem fissure", e)
		}
	}
}

func TestUnknown(t *testing.T) {
	b, c := fixture(t)
	s, err := Decode(b, c)
	if err != nil {
		t.Fatal(err)
	}
	if s.Events[0].Node != "NewNode" || s.Events[0].Mission != "Alchemy" || s.Events[1].Mission != "Void Cascade" {
		t.Fatal(s)
	}
}
func TestValidity(t *testing.T) {
	b, c := fixture(t)
	for _, x := range []string{"{", `{"Time":1,"ActiveMissions":[]}`, `{"Time":1,"ActiveMissions":[],"VoidStorms":null}`, `{"Time":1,"ActiveMissions":[{}],"VoidStorms":[]}`} {
		if _, err := Decode([]byte(x), c); err == nil {
			t.Fatal(x)
		}
	}
	if s, err := Decode([]byte(`{"Time":1,"ActiveMissions":[],"VoidStorms":[]}`), c); err != nil || len(s.Events) != 0 {
		t.Fatal(err)
	}
	for _, bad := range []string{`""`, `{}`} {
		s, err := Decode(bytes.Replace(b, []byte(`"NewNode"`), []byte(bad), 1), c)
		if err != nil || len(s.Events) != 2 {
			t.Fatal(s, err)
		}
	}
}
func TestPartialCollection(t *testing.T) {
	b, c := fixture(t)
	s, err := Decode(bytes.Replace(b, []byte(`"CrewBattleNode531"`), []byte(`""`), 1), c)
	if err != nil || len(s.Events) != 2 || !s.Incomplete[fissure.VoidStorms] || s.Incomplete[fissure.Normal] {
		t.Fatal("lost valid fissures", err, len(s.Events))
	}
}
