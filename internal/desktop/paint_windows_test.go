package desktop

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"voidfissures/internal/fissure"
)

func TestRepaintReleasesGDIObjects(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := testScreen(t)
	s.filters = true
	s.expanded[1] = true
	s.rebuild()
	frame := s.layout(1148, 553)
	count := user32.NewProc("GetGuiResources")
	draw := func() uintptr {
		c, err := newCanvas(1148, 553, 96)
		if err != nil {
			t.Fatal(err)
		}
		c.draw(s, frame, time.Now(), action{}, action{})
		c.close()
		n, _, _ := count.Call(uintptr(windows.CurrentProcess()), 0)
		return n
	}
	before := draw()
	for range 24 {
		s.scroll(frame, 1, 1)
		draw()
	}
	if after := draw(); after > before+2 {
		t.Fatalf("GDI objects grew from %d to %d during scrolling", before, after)
	}
}

func TestNodeLabelsFit(t *testing.T) {
	s := testScreen(t)
	s.filters = true
	l := s.layout(850, 360)
	narrow := s.layout(708, 360)
	p := narrow.panels[1]
	width := p.cell(0).left - p.left - 20
	for _, dpi := range []int{72, 77, 78, 84, 96, 120, 144, 192} {
		c, err := newCanvas(834, 360, dpi)
		if err != nil {
			t.Fatal(err)
		}
		if c.widthOf("Include Requiem", medium) > l.requiem[0].left-17 || c.widthOf(modeNames[2], small) > l.panels[1].cell(2).width() {
			t.Errorf("%d dpi clips filter controls", dpi)
		}
		for _, label := range []string{"Normal", "Steel", "Path", "Void", "Storms"} {
			if c.widthOf(label, small) > p.cell(0).width() {
				t.Errorf("%d dpi clips narrow header %s", dpi, label)
			}
		}
		for _, row := range s.options[0] {
			if c.widthOf(row.name, regular) > width {
				t.Errorf("%d dpi clips mission %s", dpi, row.name)
			}
		}
		for _, row := range s.options[1] {
			for _, via := range []bool{false, true} {
				region, detail := c.nodeLabel(row, width, via)
				if row.mission == "" || !strings.HasSuffix(detail, row.mission) || !strings.Contains(region+detail, row.region) {
					t.Errorf("missing mission or region for %s: %s / %s", row.name, region, detail)
				}
				if c.widthOf(row.name, regular) > width || c.widthOf(detail, small) > width || (region != "" && c.widthOf(row.name, regular)+6+c.widthOf(region, small) > width) {
					t.Errorf("%d dpi clips %s %s / %s", dpi, row.name, region, detail)
				}
			}
		}
		c.close()
	}
}

func TestExpandLinkBackground(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := testScreen(t)
	s.filters = true
	s.expanded[0] = true
	s.rebuild()
	l := s.layout(834, 360)
	for _, dpi := range []int{72, 96, 120, 144, 192} {
		c, err := newCanvas(px(l.width, dpi), px(l.height, dpi), dpi)
		if err != nil {
			t.Fatal(err)
		}
		for i, p := range l.panels {
			a := action{kind: expandList, panel: i}
			c.draw(s, l, time.Time{}, a, action{})
			gdi.NewProc("GdiFlush").Call()
			pixels := unsafe.Slice((*uint32)(c.bits), c.width*c.height)
			r := p.more()
			y := px(r.top+10, dpi) * c.width
			if pixels[y+px(r.midX(), dpi)] != pixels[y+px(r.left-4, dpi)] {
				t.Errorf("panel %d at %d dpi has a separate hover background", i, dpi)
			}
		}
		c.close()
	}
}

func TestNativePaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := testScreen(t)
	s.view.Watch, _ = s.toggle(action{kind: requiemToggle, col: 0})
	now := time.Date(2026, 12, 23, 13, 0, 0, 0, time.UTC)
	s.view.NextOmnia = map[fissure.Mode]time.Time{
		fissure.Normal:    now.Add(112 * time.Minute),
		fissure.SteelPath: now.Add(4 * time.Minute),
	}
	for i, mode := range modes {
		s.active[i] = []fissure.Event{{Mode: mode, Node: []string{"Belenus", "Tuvul Commons", "Lu-Yan"}[i], Region: []string{"Void", "Zariman", "Veil"}[i], Tier: []string{"Neo", "Omnia", "Axi"}[i], Mission: []string{"Defense", "Void Cascade", "Survival"}[i], End: now.Add([]time.Duration{2042 * time.Second, 516 * time.Second, 3031 * time.Second}[i])}}
	}
	start := now.Add(4*time.Minute + 3*time.Second)
	s.active[2] = append(s.active[2], fissure.Event{
		Mode: fissure.VoidStorms, Node: "Fenton's Field", Region: "Pluto",
		Tier: "Axi", Mission: "Survival", Start: start, End: start.Add(90 * time.Minute),
	})
	for _, size := range []struct{ width, dpi int }{{708, 72}, {850, 77}, {708, 78}, {708, 96}, {850, 120}, {1148, 144}, {708, 192}} {
		dpi := size.dpi
		for _, filters := range []bool{false, true} {
			s.filters = filters
			l := s.layout(size.width, 553)
			c, err := newCanvas(px(l.width, dpi), px(l.height, dpi), dpi)
			if err != nil {
				t.Fatal(err)
			}
			c.draw(s, l, now, action{}, action{})
			gdi.NewProc("GdiFlush").Call()
			pixels := unsafe.Slice((*uint32)(c.bits), c.width*c.height)
			colors := map[uint32]int{}
			for _, v := range pixels {
				colors[v&0xffffff]++
			}
			if colors[0x1a222f] < 1000 || colors[0x232f3f] < 1000 || colors[0xeef2f8] < 10 {
				t.Error("empty native frame", dpi, filters, colors[0xeef2f8])
			}
			if colors[rankColors["S"]] == 0 {
				t.Error("missing S-tier Arbitration", dpi, filters)
			}
			if filters {
				width := l.arbitration.width() - c.widthOf("Arbitration", medium) - 10
				if c.widthOf("Void Armageddon", bold) > width || c.widthOf("F tier", medium)+12+c.widthOf("1:00:00", mono) > width {
					t.Errorf("long Arbitration or countdown clips at %d dpi", dpi)
				}
			}
			if filters && (colors[0x92caff] < 100 || colors[0xffcb87] < 100 || colors[0xc6a9ff] < 100) {
				t.Error("missing selection fills", dpi)
			}
			if filters {
				for col, r := range l.requiem {
					filled := 0
					for y := px(r.top, dpi); y < px(r.bottom, dpi); y++ {
						for x := px(r.left, dpi); x < px(r.left+30, dpi); x++ {
							if pixels[y*c.width+x]&0xffffff == accents[col] {
								filled++
							}
						}
					}
					if (filled > px(10, dpi)*px(10, dpi)) != (col == 0) {
						t.Error("wrong Requiem check state", dpi, col, filled)
					}
				}
				x, y := l.requiem[1].left+15, l.requiem[1].midY()
				for _, edge := range []int{px(y-8, dpi), px(y+9, dpi) - 2} {
					if pixels[edge*c.width+px(x, dpi)]&0xffffff != 0x637186 {
						t.Errorf("%d dpi lost the unchecked Steel Path outline", dpi)
					}
				}
			}
			if !filters && colors[0x452e2c] < 100 {
				t.Error("missing urgent countdown")
			}
			if !filters && colors[0x352c49] < 100 {
				t.Error("missing upcoming storm countdown")
			}
			if width := c.widthOf("Next Omnia", medium) + 8 + c.widthOf("≈23:59 · 1:59:59", regular); !filters && width > l.omnia[0].width() {
				t.Errorf("Omnia time needs %d pixels, got %d at %d dpi", width, l.omnia[0].width(), dpi)
			}
			if dir := os.Getenv("VOIDFISSURES_PREVIEW"); dir != "" && dpi == 120 {
				name := "active.png"
				if filters {
					name = "filters.png"
				}
				img := image.NewRGBA(image.Rect(0, 0, c.width, c.height))
				for j, v := range pixels {
					off := 4 * j
					img.Pix[off], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3] = byte(v>>16), byte(v>>8), byte(v), 255
				}
				f, err := os.Create(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, img)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			c.close()
		}
	}
}
