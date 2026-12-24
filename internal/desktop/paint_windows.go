package desktop

import (
	"strconv"
	"strings"
	"time"

	"voidfissures/internal/fissure"
)

const (
	foreground  = 0xeef2f8
	muted       = 0xa1aec2
	panelColor  = 0x1a222f
	headerColor = 0x232f3f
	border      = 0x313c4b
	focusColor  = 0x85b8f5
)

var accents = [3]uint32{0x92caff, 0xffcb87, 0xc6a9ff}
var tierColors = map[string]uint32{"Lith": 0xe7a987, "Meso": 0xbdd1e2, "Neo": 0xf3cf83, "Axi": 0xc2affa, "Omnia": 0x7fe6d7, "Requiem": 0xfc999e}
var rankColors = map[string]uint32{"F": 0xbdd1e2, "D": 0xff9f86, "C": 0xffbf81, "B": 0xffde85, "A": 0x8fe6ac, "S": 0x7fe6e9}

func (c *canvas) segments(first, last box) {
	r := box{first.left - 4, first.top - 4, last.right + 4, last.bottom + 4}
	c.fill(r, border, 8)
	c.fill(c.inside(r), 0x101721, 7)
}

func (c *canvas) segment(b box, selected, hovered, focused bool) uint32 {
	if focused {
		c.fill(b.inset(-2), focusColor, 6)
	}
	color := uint32(0x101721)
	ink := uint32(0xadbbcc)
	if hovered {
		color = 0x243042
	}
	if selected {
		color = 0x354359
		ink = foreground
	}
	c.fill(b, color, 5)
	return ink
}

func (c *canvas) arbitration(r box, mission, rank, remaining string) {
	c.text(r, "Arbitration", medium, muted, left)
	r.left += c.widthOf("Arbitration", medium) + 10
	font, ink := bold, uint32(foreground)
	if rank == "" {
		font, ink = regular, muted
	}
	width := c.widthOf(mission, font)
	detail := 12 + c.widthOf("1:00:00", mono)
	if rank != "" {
		detail += 19 + c.widthOf(rank+" tier", medium)
	}
	value := r
	if width+detail > r.width() {
		r.bottom, value.top = r.midY(), r.midY()
	} else if mission != "" {
		value.left += width
		if rank != "" {
			value.left += 8
			c.text(value, "·", medium, muted, left)
			value.left += 11
		} else {
			value.left += 12
		}
	}
	c.text(r, mission, font, ink, left)
	if rank != "" {
		c.text(value, rank+" tier", medium, rankColors[rank], left)
		value.left += c.widthOf(rank+" tier", medium) + 12
	}
	c.text(value, remaining, mono, 0xc3cedc, left)
}

func (c *canvas) draw(s *screen, l layout, now time.Time, hover, focus action) {
	bounds := box{0, 0, l.width + 1, l.height + 1}
	c.fill(bounds, 0x101622, 0)
	c.segments(l.tabs[0], l.tabs[1])
	for i, b := range l.tabs {
		a := action{kind: activeTab + i}
		ink := c.segment(b, s.filters == (i == 1), a == hover, a == focus)
		if i == 1 {
			c.text(b, "Filters", medium, ink, center)
			continue
		}
		count := strconv.Itoa(s.total())
		if s.view.Loading {
			count = ""
		}
		w := c.widthOf("Active", medium)
		x := b.midX() - (w+c.widthOf(count, medium)+6)/2
		c.text(b.span(x, w+2), "Active", medium, ink, left)
		c.text(b.span(x+w+6, b.right-x-w-6), count, medium, 0xffda8b, left)
	}
	mission, rank, remaining := s.arbitration(now)
	c.arbitration(l.arbitration, mission, rank, remaining)
	for i, line := range l.warnings {
		r := l.warningRow
		c.text(r.band(r.top+i*r.height(), r.height()), line, regular, 0xffb298, left)
	}
	if s.filters {
		first := l.ranks[0]
		c.text(first.span(l.arbitration.right, first.left-l.arbitration.right-14), "Min rank", medium, foreground, right)
		c.segments(first, l.ranks[len(l.ranks)-1])
		for i, b := range l.ranks {
			a := action{kind: rankChoice, col: i}
			ink := c.segment(b.span(b.left+1, b.width()-2), i == s.prefs.MinArbitrationRank, a == hover, a == focus)
			c.text(b, fissure.ArbitrationRanks[i], medium, ink, center)
		}
		c.text(l.search.span(17, l.requiem[0].left-17), "Include Requiem", medium, foreground, left)
		for col, r := range l.requiem {
			target := action{kind: requiemToggle, col: col}
			if target == hover {
				c.fill(r, 0x202b3b, 5)
			}
			c.checkbox(r.left+15, r.midY(), target, hover, focus, s.view.Watch[modes[col]].Requiem, false)
			c.text(r.span(r.left+32, r.width()-32), modeNames[col], medium, accents[col], left)
		}
		stroke := uint32(0x39475a)
		if focus.kind == searchBox {
			stroke = focusColor
		}
		c.fill(l.search, stroke, 6)
		c.fill(c.inside(l.search), 0x0d141e, 5)
	}
	for i, p := range l.panels {
		c.fill(p.box, border, 9)
		inside := c.inside(p.box)
		c.fill(inside, panelColor, 8)
		c.fill(inside.band(inside.top, 47), headerColor, 8)
		c.fill(inside.band(p.top+18, 30), headerColor, 0)
		c.fill(inside.band(p.top+47, 1), 0x374353, 0)
		name := modeNames[i]
		if s.filters {
			name = [2]string{"Mission types", "Nodes"}[i]
			if s.query == "" {
				a := action{kind: expandList, panel: i}
				label := "Show more"
				if s.expanded[i] {
					label = "Show fewer"
				}
				b := p.more().inset(7)
				if a == focus {
					w := c.widthOf(label, small)
					outline := b.span(b.right-w-6, w+12)
					c.fill(outline, focusColor, 5)
					c.fill(c.inside(outline), headerColor, 4)
				}
				ink := uint32(0xa6cfff)
				if a == hover {
					ink = foreground
				}
				c.text(b, label, small, ink, right)
			}
			header := inside.band(p.top+48, p.body-p.top-48)
			c.fill(header, 0x171e29, 0)
			c.text(header.span(p.left+16, p.cell(0).left-p.left-18), [2]string{"Mission type", "Node"}[i], small, muted, left)
			for col, m := range modeNames {
				cell := p.cell(col).band(header.top, header.height())
				if first, second, split := strings.Cut(m, " "); split && p.modeWidth < wideModeWidth {
					c.text(cell.band(cell.midY()-16, 16), first, small, accents[col], center)
					c.text(cell.band(cell.midY(), 16), second, small, accents[col], center)
				} else {
					c.text(cell, m, small, accents[col], center)
				}
			}
			c.fill(header.band(p.body-1, 1), border, 0)
		}
		c.text(inside.band(p.top, 48).span(p.left+16, p.width()-32), name, heading, foreground, left)
		if p.count == 0 {
			label := emptyLabel(s.view)
			if s.filters {
				label = "No results"
			}
			c.text(inside.band(p.body, 75), label, regular, muted, center)
		}
		for j := 0; j < min(p.capacity, p.count); j++ {
			r := inside.band(p.body+j*p.rowHeight, p.rowHeight)
			if j > 0 {
				c.fill(r.band(r.top, 1), border, 0)
			}
			index := s.offset[i] + j
			if s.filters {
				c.rule(s, p, r, i, index, hover, focus)
			} else {
				c.mission(r, s.active[i][index], now)
			}
		}
		if p.limit() > 0 {
			color := uint32(0x788ba5)
			if hover == (action{kind: scrollBar, panel: i}) {
				color = muted
			}
			c.fill(p.thumb(s.offset[i]).inset(2), color, 5)
		}
	}
	for i, r := range l.omnia {
		if r.width() == 0 {
			continue
		}
		at := s.view.NextOmnia[modes[i]]
		value := "Updating…"
		if at.After(now) {
			value = "≈" + at.Local().Format("15:04") + " · " + countdown(at.Sub(now))
		}
		c.text(r, "Next Omnia", medium, tierColors["Omnia"], left)
		c.text(r, value, regular, 0xc3cedc, right)
	}
}

func (c *canvas) label(r box, name, region string, f face) {
	w := c.widthOf(name, f)
	if region != "" && w+6+c.widthOf(region, small) > r.width() && r.height() >= 36 {
		c.text(r.band(r.midY()-18, 18), name, f, foreground, left)
		c.text(r.band(r.midY(), 17), region, small, muted, left)
		return
	}
	c.text(r, name, f, foreground, left)
	r.left += w + 5
	c.text(r, region, small, muted, left)
}

func (c *canvas) nodeLabel(row filterRow, width int, via bool) (region, detail string) {
	if row.region != "" && c.widthOf(row.name, regular)+6+c.widthOf(row.region, small) > width {
		prefix := row.region + " · "
		if via && c.widthOf(prefix+"via "+row.mission, small) <= width {
			prefix += "via "
		}
		return "", prefix + row.mission
	}
	if via {
		return row.region, "Via " + row.mission
	}
	return row.region, row.mission
}

func (c *canvas) rule(s *screen, p panel, r box, kind, index int, hover, focus action) {
	row := s.rows[kind][index]
	if hover.kind == cell && hover.panel == kind && hover.row == index {
		c.fill(r.inset(1), 0x202b3b, 4)
	}
	label := r.span(r.left+15, p.cell(0).left-r.left-19)
	var via [3]bool
	if kind == 1 {
		via = s.viaMission(row)
		region, detail := c.nodeLabel(row, label.width(), via != [3]bool{})
		c.label(label.band(r.midY()-18, 18), row.name, region, regular)
		c.text(label.band(r.midY(), 17), detail, small, muted, left)
	} else {
		c.text(label, row.name, regular, foreground, left)
	}
	for col, enabled := range row.modes {
		if !enabled {
			c.text(p.cell(col).band(r.top, r.height()), "—", regular, 0x697991, center)
			continue
		}
		c.checkbox(p.cell(col).midX(), r.midY(), action{cell, kind, index, col}, hover, focus, s.checked(kind, row, col), via[col])
	}
}

func (c *canvas) checkbox(x, y int, target, hover, focus action, checked, viaType bool) {
	b := box{x - 8, y - 8, x + 9, y + 9}
	if focus == target {
		c.fill(b.inset(-4), focusColor, 6)
		c.fill(b.inset(-2), panelColor, 5)
	}
	accent := accents[target.col]
	if checked {
		c.fill(b, accent, 4)
		c.check(x, y)
	} else {
		edge := uint32(0x637186)
		if viaType || hover == target {
			edge = accent
		}
		c.fill(b, edge, 4)
		c.fill(c.inside(b), 0x101722, 3)
		if viaType {
			c.fill(box{x - 4, y - 1, x + 5, y + 2}, accent, 1)
		}
	}
}

func (c *canvas) mission(r box, e fissure.Event, now time.Time) {
	d := e.End.Sub(now)
	prefix, font := "", mono
	bg, ink := uint32(0x283344), uint32(0xe5edf8)
	if e.Start.After(now) {
		d = e.Start.Sub(now)
		prefix, font = "Starts in ", medium
		bg, ink = 0x352c49, accents[2]
	} else if d < 10*time.Minute {
		bg, ink = 0x452e2c, 0xffb298
	}
	value := prefix + countdown(d)
	width := c.widthOf(value, font) + 16
	clock := r.span(r.right-width-15, width).band(r.midY()-13, 26)
	c.fill(clock, bg, 5)
	c.text(clock, value, font, ink, center)
	content := r.span(r.left+15, r.width()-30)
	name := content.span(content.left, clock.left-content.left-6)
	line := name.band(r.top+39, 22)
	if r.width() < 320 {
		c.text(content.band(r.top+5, 19), e.Node, bold, foreground, left)
		c.text(name.band(r.midY()-9, 18), e.Region, small, muted, left)
		line = content.band(r.bottom-25, 20)
	} else {
		region := ""
		if e.Region != "" {
			region = "(" + e.Region + ")"
		}
		if region != "" && c.widthOf(e.Node, bold)+c.widthOf(region, small)+6 > name.width() {
			c.label(name.band(r.top+6, 37), e.Node, region, bold)
		} else {
			c.label(name.band(r.top+12, 22), e.Node, region, bold)
		}
	}
	color, ok := tierColors[e.Tier]
	if !ok {
		color = muted
	}
	c.text(line, e.Tier, medium, color, left)
	line.left += c.widthOf(e.Tier, medium) + 6
	c.text(line, "·", medium, muted, left)
	line.left += 10
	c.text(line, e.Mission, regular, 0xc3cedc, left)
}
