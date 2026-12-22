package desktop

import (
	"testing"
	"voidfissures/internal/fissure"
	"voidfissures/internal/tracker"
)

type backend struct{ w fissure.Watch }

func (b *backend) Change(w fissure.Watch) error { b.w = w; return nil }
func (b *backend) View() tracker.View           { return tracker.View{Watch: b.w} }
func TestBridge(t *testing.T) {
	c, err := fissure.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	b := &Bridge{source: &backend{}, catalog: c}
	if b.SetWatch(nil) == nil {
		t.Fatal("accepted invalid watch")
	}
	w := fissure.Defaults()
	if err = b.SetWatch(w); err != nil {
		t.Fatal(err)
	}
	m := b.Initial()
	if len(m.Pins[fissure.Normal].Missions) != 3 || m.Nodes["SolNode232"].Name != "Tuvul Commons" || len(m.View.Watch[fissure.VoidStorms].Nodes) != 4 {
		t.Fatal("incomplete model")
	}
}
