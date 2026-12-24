package desktop

import (
	"slices"
	"testing"
	"time"

	"voidfissures/internal/fissure"
)

func TestPanelLayout(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	for _, size := range [][2]int{{708, 360}, {840, 375}, {1148, 553}, {1400, 800}} {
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
func TestCompactDashboard(t *testing.T) {
	s := testScreen(t)
	l := s.layout(850, 553)
	if l.panels[0].capacity < 6 || l.tabs[0].bottom >= l.panels[0].top {
		t.Fatal("expected room for six active rows", l)
	}
	s.filters = true
	s.expanded[1] = true
	s.rebuild()
	l = s.layout(850, 553)
	if l.panels[1].capacity < 8 {
		t.Fatal("expected room for eight filter rows", l.panels[1])
	}
	s.view.FeedError = "Refresh timed out."
	s.view.SettingsError = "file"
	s.view.NotificationError = "notification"
	for _, width := range []int{708, 834, 1148} {
		l = s.layout(width, 360)
		p := l.panels[1]
		if l.tabs[0].bottom >= l.search.top || l.search.bottom >= p.top || p.bottom > l.height {
			t.Fatal("controls overlap with warnings", l)
		}
		if p.track().width() < 14 || p.cell(2).right > p.track().left {
			t.Fatal("scrollbar too narrow or covering a cell", p.track(), p.cell(2))
		}
		for _, offset := range []int{0, p.limit()} {
			b := p.thumb(offset)
			if b.height() < 28 || b.top < p.track().top || b.bottom > p.track().bottom || l.hit(s, b.midX(), b.midY()).kind != scrollBar {
				t.Fatal("unusable thumb", b)
			}
		}
	}
}

func TestRequiemControls(t *testing.T) {
	s := testScreen(t)
	isRequiem := func(a action) bool { return a.kind == requiemToggle }
	if slices.ContainsFunc(s.layout(1148, 553).order(s), isRequiem) {
		t.Fatal("tier controls on Active")
	}
	s.filters = true
	s.expanded[0] = true
	for _, query := range []string{"", "tuvul", "no matches"} {
		s.search(query)
		for _, size := range [][2]int{{708, 360}, {834, 360}, {1148, 553}, {1400, 800}} {
			l := s.layout(size[0], size[1])
			if l.requiem[0].right > l.requiem[1].left || l.requiem[1].right > l.search.left {
				t.Fatal("overlapping controls", l)
			}
			order := l.order(s)
			for col, r := range l.requiem {
				want := action{kind: requiemToggle, col: col}
				if l.hit(s, r.left+14, r.midY()) != want || l.hit(s, r.midX(), r.midY()) != want || !slices.Contains(order, want) {
					t.Fatal("unreachable Requiem switch", col, size, query)
				}
			}
			if slices.Contains(order, action{kind: requiemToggle, col: 2}) {
				t.Fatal("Requiem control for storms")
			}
		}
	}
}

func TestVirtualRows(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	s.expanded[1] = true
	s.rebuild()
	l := s.layout(708, 553)
	p := l.panels[1]
	if p.count <= p.capacity || p.capacity < 7 || p.capacity > 11 {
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
	l = s.layout(708, 553)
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

func TestOmniaBelowMissions(t *testing.T) {
	s := testScreen(t)
	now := time.Now()
	s.view.NextOmnia = map[fissure.Mode]time.Time{fissure.Normal: now.Add(time.Hour), fissure.SteelPath: now.Add(time.Minute)}
	if !s.missionsTicking() || s.total() != 0 {
		t.Fatal("estimates should tick without counting as matches")
	}
	s.active[1] = make([]fissure.Event, 10)
	l := s.layout(708, 360)
	s.scroll(l, 1, 10)
	if s.offset[1] != 7 {
		t.Fatal("expected to scroll to the final three missions", s.offset)
	}
	for i, r := range l.omnia {
		p := l.panels[i]
		if r.top < p.bottom || r.bottom > l.height || r.left < p.left || r.right > p.right || r.height() < 18 {
			t.Fatal("estimate outside its column", r, p)
		}
	}
	s.filters = true
	if s.layout(708, 360).omnia != [2]box{} || s.missionsTicking() {
		t.Fatal("estimates leaked into Filters")
	}
}

func TestMinimumActiveWindowAt80Percent(t *testing.T) {
	s := testScreen(t)
	now := time.Now()
	s.view.NextOmnia = map[fissure.Mode]time.Time{fissure.Normal: now.Add(time.Hour), fissure.SteelPath: now.Add(time.Minute)}
	for i := range s.active {
		s.active[i] = make([]fissure.Event, 3)
	}
	check := func(width, height int) {
		t.Helper()
		l := s.layout(width, height)
		if r, n := l.warningRow, len(l.warnings); n > 0 && (r.top < l.arbitration.bottom || r.left < l.tabs[1].right || r.top+n*r.height() > l.panels[0].top) {
			t.Errorf("%d warnings overlap Arbitration, tabs or missions", n)
		}
		for i, p := range l.panels {
			if p.limit() != 0 || p.bottom > l.height {
				t.Errorf("%dx%d: %s cannot show three missions with %d warnings", width, height, modeNames[i], len(l.warnings))
			}
		}
		for i, r := range l.omnia {
			if s.view.NextOmnia != nil && (r.top < l.panels[i].bottom || r.bottom > l.height || r.height() < 18) {
				t.Errorf("%dx%d: %s estimate clipped or overlapping missions", width, height, modeNames[i])
			}
		}
	}
	check(718, 353)
	check(716, 352)
	s.view.NotificationError = "disabled"
	check(716, 352)
	s.view.SettingsError = "read only"
	check(716, 352)
	s.view.FeedError = "offline"
	s.view.NextOmnia = nil
	check(716, 352)
}
