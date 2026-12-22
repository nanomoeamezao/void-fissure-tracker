package desktop

import (
	"voidfissures/internal/fissure"
	"voidfissures/internal/settings"
	"voidfissures/internal/tracker"
)

type Model struct {
	Nodes  map[string]fissure.Node `json:"nodes"`
	Pins   fissure.Watch           `json:"pins"`
	View   tracker.View            `json:"view"`
	Hidden bool                    `json:"hidden"`
}
type Bridge struct {
	source interface {
		View() tracker.View
		Change(fissure.Watch) error
	}
	catalog fissure.Catalog
	hidden  func() bool
}

func (b *Bridge) Initial() Model {
	return Model{b.catalog.Nodes, fissure.Defaults(), b.source.View(), b.hidden != nil && b.hidden()}
}
func (b *Bridge) SetWatch(w fissure.Watch) error {
	if err := settings.Validate(w); err != nil {
		return err
	}
	return b.source.Change(w)
}
