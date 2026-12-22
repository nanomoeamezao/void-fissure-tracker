package desktop

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi          = windows.NewLazySystemDLL("gdi32.dll")
	selectObject = gdi.NewProc("SelectObject")
	deleteObject = gdi.NewProc("DeleteObject")
	setColor     = gdi.NewProc("SetTextColor")
	drawText     = user32.NewProc("DrawTextW")
	fillRect     = user32.NewProc("FillRect")
	rectRound    = gdi.NewProc("RoundRect")
)

type rect struct{ left, top, right, bottom int32 }
type bitmapHeader struct {
	size               uint32
	width, height      int32
	planes, depth      uint16
	compression, bytes uint32
	x, y               int32
	colors, important  uint32
}
type face int

const (
	regular face = iota
	small
	medium
	bold
	heading
	mono
)

type canvas struct {
	dc, bitmap, oldBitmap, oldFont, brush uintptr
	bits                                  unsafe.Pointer
	width, height, dpi                    int
	fonts                                 [6]uintptr
}

func px(n, dpi int) int { return (n*dpi + 48) / 96 }
func dp(n, dpi int) int { return (n*96 + dpi/2) / dpi }
func (c *canvas) scale(b box) rect {
	return rect{int32(px(b.left, c.dpi)), int32(px(b.top, c.dpi)), int32(px(b.right, c.dpi)), int32(px(b.bottom, c.dpi))}
}
func (c *canvas) inside(b box) box {
	if c.dpi >= 96 {
		return b.inset(1)
	}
	r := c.scale(b)
	return box{dp(int(r.left)+1, c.dpi), dp(int(r.top)+1, c.dpi), dp(int(r.right)-1, c.dpi), dp(int(r.bottom)-1, c.dpi)}
}
func rgb(hex uint32) uintptr { return uintptr(hex&0xff00 | (hex&255)<<16 | hex>>16) }
func fontFor(f face, dpi int) uintptr {
	size := [...]int{13, 12, 13, 14, 15, 14}[f]
	weight := [...]int{400, 400, 600, 600, 600, 600}[f]
	family := "Segoe UI"
	if f == mono {
		family = "Consolas"
	}
	h, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(-px(size, dpi)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(family))))
	return h
}
func newCanvas(width, height, dpi int) (*canvas, error) {
	c := &canvas{width: width, height: height, dpi: dpi}
	dc, _, err := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("drawing context: %w", err)
	}
	c.dc = dc
	header := bitmapHeader{width: int32(width), height: -int32(height), planes: 1, depth: 32}
	header.size = uint32(unsafe.Sizeof(header))
	bmp, _, err := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&c.bits)), 0, 0)
	if bmp == 0 {
		gdi.NewProc("DeleteDC").Call(dc)
		return nil, fmt.Errorf("drawing buffer: %w", err)
	}
	c.bitmap = bmp
	c.oldBitmap, _, _ = selectObject.Call(dc, bmp)
	c.brush, _, _ = gdi.NewProc("GetStockObject").Call(18)
	pen, _, _ := gdi.NewProc("GetStockObject").Call(8)
	selectObject.Call(dc, pen)
	selectObject.Call(dc, c.brush)
	gdi.NewProc("SetBkMode").Call(dc, 1)
	return c, nil
}
func (c *canvas) close() {
	if c.oldFont != 0 {
		selectObject.Call(c.dc, c.oldFont)
	}
	selectObject.Call(c.dc, c.oldBitmap)
	gdi.NewProc("DeleteDC").Call(c.dc)
	deleteObject.Call(c.bitmap)
	for _, f := range c.fonts {
		if f != 0 {
			deleteObject.Call(f)
		}
	}
}
func (c *canvas) fill(b box, color uint32, radius int) {
	if b.width() <= 0 || b.height() <= 0 {
		return
	}
	r := c.scale(b)
	gdi.NewProc("SetDCBrushColor").Call(c.dc, rgb(color))
	if radius > 0 {
		n := uintptr(px(radius*2, c.dpi))
		rectRound.Call(c.dc, uintptr(r.left), uintptr(r.top), uintptr(r.right), uintptr(r.bottom), n, n)
	} else {
		r.bottom = max(r.top+1, r.bottom)
		fillRect.Call(c.dc, uintptr(unsafe.Pointer(&r)), c.brush)
	}
}
func (c *canvas) font(f face) {
	if c.fonts[f] == 0 {
		c.fonts[f] = fontFor(f, c.dpi)
	}
	old, _, _ := selectObject.Call(c.dc, c.fonts[f])
	if c.oldFont == 0 {
		c.oldFont = old
	}
}
func (c *canvas) widthOf(text string, f face) int {
	c.font(f)
	v := windows.StringToUTF16(text)
	var size struct{ w, h int32 }
	gdi.NewProc("GetTextExtentPoint32W").Call(c.dc, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)-1), uintptr(unsafe.Pointer(&size)))
	return (int(size.w)*96 + c.dpi - 1) / c.dpi
}

const (
	left   = 0
	center = 1
	right  = 2
)

func (c *canvas) text(r box, text string, f face, color uint32, align int) {
	if text == "" || r.width() <= 0 {
		return
	}
	c.font(f)
	setColor.Call(c.dc, rgb(color))
	rect := c.scale(r)
	v := windows.StringToUTF16(text)
	drawText.Call(c.dc, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)-1), uintptr(unsafe.Pointer(&rect)), uintptr(align|0x4|0x20|0x800|0x8000))
}
func (c *canvas) check(x, y int) {
	pen, _, _ := gdi.NewProc("CreatePen").Call(0, uintptr(px(2, c.dpi)), rgb(0x162336))
	old, _, _ := selectObject.Call(c.dc, pen)
	gdi.NewProc("MoveToEx").Call(c.dc, uintptr(px(x-4, c.dpi)), uintptr(px(y, c.dpi)), 0)
	line := gdi.NewProc("LineTo")
	line.Call(c.dc, uintptr(px(x-1, c.dpi)), uintptr(px(y+3, c.dpi)))
	line.Call(c.dc, uintptr(px(x+5, c.dpi)), uintptr(px(y-3, c.dpi)))
	selectObject.Call(c.dc, old)
	deleteObject.Call(pen)
}
