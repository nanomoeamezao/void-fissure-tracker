package desktop

import (
	"testing"
	"time"

	"voidfissures/internal/fissure"
)

func TestPanelLayout(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	for _, size := range [][2]int{{840, 375}, {1148, 553}, {1400, 800}} {
		l := s.layout(size[0], size[1])
		if l.panels[0].right >= l.panels[1].left || l.panels[1].right > size[0] || l.panels[1].top <= l.search.bottom {
			t.Fatal(l)
		}
		if l.hit(s, l.tabs[0].left+5, 35).kind != activeTab {
			t.Fatal("Active tab unreachable")
		}
		p := l.panels[1]
		x, y := p.cell(0).midX(), p.body+10
		target := l.hit(s, x, y)
		if target != (action{cell, 1, 0, 0}) || l.hit(s, p.cell(2).midX(), y).kind != none {
			t.Fatal("checkbox geometry", target)
		}
		if p.capacity >= 7 && l.hit(s, p.cell(2).midX(), y+6*40) != (action{cell, 1, 6, 2}) {
			t.Fatal("last storm node missing")
		}
	}
}
func TestVirtualRows(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	s.expanded[1] = true
	s.rebuild()
	l := s.layout(1148, 553)
	p := l.panels[1]
	if p.count < 200 || p.capacity < 7 || p.capacity > 11 {
		t.Fatal(p)
	}
	s.scroll(l, 1, 10000)
	if s.offset[0] != 0 || s.offset[1] != p.count-p.capacity {
		t.Fatal(s.offset)
	}
	row := s.rows[1][p.count-1]
	col := 0
	if !row.modes[0] {
		col = 2
	}
	target := l.hit(s, p.cell(col).midX(), p.body+(p.capacity-1)*40+15)
	if target.row != p.count-1 || target.kind != cell {
		t.Fatal("wrong scrolled row", target)
	}
	if l.hit(s, p.right-5, p.bottom-5).kind != scrollBar {
		t.Fatal("scroll thumb unreachable")
	}
	s.search("fenton")
	l = s.layout(1148, 553)
	if s.offset[1] != 0 || l.panels[1].count != 1 || l.hit(s, p.right-45, p.top+15).kind == expandList {
		t.Fatal("old geometry after search")
	}
}
func TestActiveScrolling(t *testing.T) {
	s := testScreen(t)
	for i := 0; i < 30; i++ {
		s.active[2] = append(s.active[2], fissure.Event{End: time.Now().Add(time.Hour)})
	}
	l := s.layout(1148, 553)
	if l.panels[2].left <= l.panels[1].right || l.panels[2].capacity < 4 {
		t.Fatal(l)
	}
	s.scroll(l, 2, 2)
	if s.offset[2] != 2 || s.offset[1] != 0 {
		t.Fatal(s.offset)
	}
	s.active[2] = nil
	s.layout(1148, 553)
	if s.offset[2] != 0 {
		t.Fatal("expired rows kept old offset")
	}
}
