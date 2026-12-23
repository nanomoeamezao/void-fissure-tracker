package desktop

import "voidfissures/internal/fissure"

type box struct{ left, top, right, bottom int }

func (r box) width() int             { return r.right - r.left }
func (r box) height() int            { return r.bottom - r.top }
func (r box) midX() int              { return (r.left + r.right) / 2 }
func (r box) midY() int              { return (r.top + r.bottom) / 2 }
func (r box) contains(x, y int) bool { return x >= r.left && x < r.right && y >= r.top && y < r.bottom }
func (r box) inset(d int) box        { return box{r.left + d, r.top + d, r.right - d, r.bottom - d} }
func (r box) band(y, h int) box      { return box{r.left, y, r.right, y + h} }
func (r box) span(x, w int) box      { return box{x, r.top, x + w, r.bottom} }

type panel struct {
	box
	body, rowHeight, count, capacity, modeWidth int
}

const (
	scrollGutter     = 15
	filterLabelWidth = 164
	wideModeWidth    = 72
	omniaHeight      = 28
)

func (p panel) more() box { return box{p.right - 103, p.top + 4, p.right - 9, p.top + 44} }
func (p panel) cell(col int) box {
	return p.span(p.right-scrollGutter-(3-col)*p.modeWidth, p.modeWidth)
}
func (p panel) limit() int { return max(0, p.count-p.capacity) }
func (p panel) track() box { return box{p.right - scrollGutter, p.body + 2, p.right - 1, p.bottom - 2} }
func (p panel) thumb(offset int) box {
	r := p.track()
	height := min(r.height(), max(28, r.height()*p.capacity/max(1, p.count)))
	return r.band(r.top+(r.height()-height)*offset/max(1, p.limit()), height)
}

type layout struct {
	width, height int
	tabs          [2]box
	arbitration   box
	ranks         [len(fissure.ArbitrationRanks)]box
	omnia         [2]box
	requiem       [2]box
	search        box
	panels        []panel
	warnings      []string
	warningRow    box
}

func (s *screen) layout(width, height int) layout {
	l := layout{width: width, height: height, warnings: warnings(s.view)}
	l.tabs = [2]box{{20, 12, 101, 44}, {104, 12, 169, 44}}
	l.arbitration = box{l.tabs[1].right + 20, 8, width - 16, 48}
	columns, header, row := 3, 48, 72
	top := l.tabs[0].bottom + 12
	if n := len(l.warnings); n > 0 {
		belowWarnings := top + n*22 + 12
		if !s.filters && height-belowWarnings < header+3*row+omniaHeight {
			const lineHeight = 17
			y := max(2, l.tabs[0].midY()-(n+1)*lineHeight/2)
			l.arbitration = l.arbitration.band(y, lineHeight)
			l.warningRow = l.arbitration.band(l.arbitration.bottom, lineHeight)
			top = max(top, l.warningRow.top+n*lineHeight+2)
		} else {
			l.warningRow = box{18, top, width - 18, top + 22}
			top = belowWarnings
		}
	}
	modeWidth := 0
	if s.filters {
		rankWidth := 32
		if width < 740 {
			rankWidth = 28
		}
		for i := range l.ranks {
			l.ranks[i] = l.tabs[1].span(width-20-(len(l.ranks)-i)*rankWidth, rankWidth)
		}
		l.arbitration.right = l.ranks[0].left - 92
		columns, header, row = 2, 81, 40
		panelWidth := (width-18)/columns - 14
		modeWidth = max(wideModeWidth, (panelWidth-26)*18/100)
		if available := panelWidth - scrollGutter - filterLabelWidth; available < 3*wideModeWidth {
			modeWidth = available / 3
			header += 9
		}
		l.search = box{width - 317, top + 1, width - 17, top + 36}
		l.requiem = [2]box{l.search.span(146, 92), l.search.span(242, 112)}
		top += 52
	}
	for i := range columns {
		left := 16 + (width-18)*i/columns
		right := 16 + (width-18)*(i+1)/columns - 14
		count := len(s.active[i])
		if s.filters {
			count = len(s.rows[i])
		}
		body := top + header
		footer := 0
		if !s.filters && i < len(l.omnia) && !s.view.NextOmnia[modes[i]].IsZero() {
			footer = omniaHeight
		}
		n := max(1, (height-body-max(16, footer))/row)
		bottom := body + min(n, count)*row
		if count == 0 {
			bottom = body + 76
		}
		if footer > 0 {
			l.omnia[i] = box{left + 10, bottom + 4, right - 10, bottom + footer}
		}
		p := panel{box{left, top, right, bottom}, body, row, count, n, modeWidth}
		s.offset[i] = min(s.offset[i], p.limit())
		l.panels = append(l.panels, p)
	}
	return l
}
func (s *screen) scroll(l layout, i, by int) {
	p := l.panels[i]
	s.offset[i] = max(0, min(s.offset[i]+by, p.limit()))
}

const (
	none = iota
	activeTab
	filterTab
	rankChoice
	searchBox
	requiemToggle
	expandList
	cell
	scrollBar
)

type action struct{ kind, panel, row, col int }

func (l layout) hit(s *screen, x, y int) action {
	for i, r := range l.tabs {
		if r.contains(x, y) {
			return action{kind: activeTab + i}
		}
	}
	if s.filters {
		for i, r := range l.ranks {
			if r.contains(x, y) {
				return action{kind: rankChoice, col: i}
			}
		}
		if l.search.contains(x, y) {
			return action{kind: searchBox}
		}
		for col, r := range l.requiem {
			if r.contains(x, y) {
				return action{kind: requiemToggle, col: col}
			}
		}
	}
	for i, p := range l.panels {
		if !p.contains(x, y) {
			continue
		}
		if p.limit() > 0 && p.track().contains(x, y) {
			return action{kind: scrollBar, panel: i}
		}
		if !s.filters {
			break
		}
		if s.query == "" && p.more().contains(x, y) {
			return action{kind: expandList, panel: i}
		}
		if y < p.body || p.count == 0 {
			break
		}
		index := s.offset[i] + (y-p.body)/p.rowHeight
		for col, ok := range s.rows[i][index].modes {
			if ok && p.cell(col).contains(x, y) {
				return action{cell, i, index, col}
			}
		}
	}
	return action{}
}
func (l layout) order(s *screen) []action {
	a := []action{{kind: activeTab}, {kind: filterTab}}
	if s.filters {
		a = append(a, action{kind: rankChoice, col: s.prefs.MinArbitrationRank})
		a = append(a, action{kind: searchBox})
		for col := range l.requiem {
			a = append(a, action{kind: requiemToggle, col: col})
		}
		for i, p := range l.panels {
			if s.query == "" {
				a = append(a, action{kind: expandList, panel: i})
			}
			for row := range p.count {
				for col, ok := range s.rows[i][row].modes {
					if ok {
						a = append(a, action{cell, i, row, col})
					}
				}
			}
		}
	}
	return a
}
