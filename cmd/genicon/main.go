package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	assets := filepath.Join(root, "assets")
	_ = os.MkdirAll(assets, 0755)

	sizes := []int{16, 32, 48, 64, 128, 256}
	var pngs [][]byte
	for _, s := range sizes {
		img := renderIcon(s)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			panic(err)
		}
		pngs = append(pngs, buf.Bytes())
		if s == 256 {
			if err := os.WriteFile(filepath.Join(assets, "icon.png"), buf.Bytes(), 0644); err != nil {
				panic(err)
			}
		}
	}
	ico := buildICO(pngs, sizes)
	out := filepath.Join(assets, "icon.ico")
	if err := os.WriteFile(out, ico, 0644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", out)
}

func renderIcon(size int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	bg := color.RGBA{R: 0x1B, G: 0x1F, B: 0x23, A: 0xFF}
	white := color.RGBA{R: 0xF0, G: 0xF3, B: 0xF6, A: 0xFF}
	green := color.RGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF}
	dark := color.RGBA{R: 0x0D, G: 0x11, B: 0x17, A: 0xFF}

	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)

	cx, cy := float64(size)/2, float64(size)/2
	r := float64(size) * 0.46
	fillRoundedRect(img, 0, 0, size, size, int(float64(size)*0.18), bg)

	// Cat head (circle)
	headR := r * 0.55
	fillCircle(img, cx, cy+headR*0.05, headR, white)

	// Ears (triangles)
	earH := headR * 0.85
	fillTriangle(img,
		cx-headR*0.75, cy-headR*0.15,
		cx-headR*0.15, cy-headR*0.15,
		cx-headR*0.55, cy-headR*0.15-earH,
		white)
	fillTriangle(img,
		cx+headR*0.15, cy-headR*0.15,
		cx+headR*0.75, cy-headR*0.15,
		cx+headR*0.55, cy-headR*0.15-earH,
		white)

	// Eyes
	eyeY := cy - headR*0.05
	eyeR := headR * 0.12
	fillCircle(img, cx-headR*0.28, eyeY, eyeR, dark)
	fillCircle(img, cx+headR*0.28, eyeY, eyeR, dark)

	// Green lightning bolt — lower-right accent for tray recognition
	drawBolt(img, cx+headR*0.72, cy+headR*0.42, headR*0.85, green)

	return img
}

func fillRoundedRect(img *image.RGBA, x0, y0, w, h, rad int, c color.Color) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if insideRoundRect(x, y, x0, y0, w, h, rad) {
				img.Set(x, y, c)
			}
		}
	}
}

func insideRoundRect(x, y, x0, y0, w, h, rad int) bool {
	if rad <= 0 {
		return true
	}
	cx, cy := x, y
	// corners
	if x < x0+rad && y < y0+rad {
		cx, cy = x0+rad, y0+rad
		return dist2(x, y, cx, cy) <= rad*rad
	}
	if x >= x0+w-rad && y < y0+rad {
		cx, cy = x0+w-1-rad, y0+rad
		return dist2(x, y, cx, cy) <= rad*rad
	}
	if x < x0+rad && y >= y0+h-rad {
		cx, cy = x0+rad, y0+h-1-rad
		return dist2(x, y, cx, cy) <= rad*rad
	}
	if x >= x0+w-rad && y >= y0+h-rad {
		cx, cy = x0+w-1-rad, y0+h-1-rad
		return dist2(x, y, cx, cy) <= rad*rad
	}
	return true
}

func dist2(x, y, cx, cy int) int {
	dx, dy := x-cx, y-cy
	return dx*dx + dy*dy
}

func fillCircle(img *image.RGBA, cx, cy, r float64, c color.Color) {
	rr := int(math.Ceil(r))
	r2 := r * r
	for y := int(cy) - rr; y <= int(cy)+rr; y++ {
		for x := int(cx) - rr; x <= int(cx)+rr; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= r2 {
				if image.Pt(x, y).In(img.Bounds()) {
					img.Set(x, y, c)
				}
			}
		}
	}
}

func fillTriangle(img *image.RGBA, x1, y1, x2, y2, x3, y3 float64, c color.Color) {
	minX := int(math.Floor(min3(x1, x2, x3)))
	maxX := int(math.Ceil(max3(x1, x2, x3)))
	minY := int(math.Floor(min3(y1, y2, y3)))
	maxY := int(math.Ceil(max3(y1, y2, y3)))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if pointInTriangle(float64(x)+0.5, float64(y)+0.5, x1, y1, x2, y2, x3, y3) {
				if image.Pt(x, y).In(img.Bounds()) {
					img.Set(x, y, c)
				}
			}
		}
	}
}

func pointInTriangle(px, py, x1, y1, x2, y2, x3, y3 float64) bool {
	d1 := sign(px, py, x1, y1, x2, y2)
	d2 := sign(px, py, x2, y2, x3, y3)
	d3 := sign(px, py, x3, y3, x1, y1)
	hasNeg := (d1 < 0) || (d2 < 0) || (d3 < 0)
	hasPos := (d1 > 0) || (d2 > 0) || (d3 > 0)
	return !(hasNeg && hasPos)
}

func sign(px, py, x1, y1, x2, y2 float64) float64 {
	return (px-x2)*(y1-y2) - (x1-x2)*(py-y2)
}

func drawBolt(img *image.RGBA, cx, cy, h float64, c color.Color) {
	// Zigzag lightning as two triangles + middle band
	w := h * 0.35
	pts := [][2]float64{
		{cx - w*0.1, cy - h*0.55},
		{cx + w*0.55, cy - h*0.55},
		{cx + w*0.05, cy - h*0.05},
		{cx + w*0.7, cy - h*0.05},
		{cx - w*0.35, cy + h*0.55},
		{cx - w*0.05, cy + h*0.05},
		{cx - w*0.55, cy + h*0.05},
	}
	// Fill polygon via scanline of triangles fan
	ox, oy := pts[0][0], pts[0][1]
	for i := 1; i+1 < len(pts); i++ {
		fillTriangle(img, ox, oy, pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], c)
	}
}

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }

func buildICO(pngs [][]byte, sizes []int) []byte {
	var buf bytes.Buffer
	count := len(pngs)
	// ICONDIR
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(count))

	offset := 6 + 16*count
	type entry struct {
		w, h  byte
		size  uint32
		off   uint32
		bytes []byte
	}
	entries := make([]entry, count)
	for i, p := range pngs {
		w := sizes[i]
		wb := byte(w)
		if w >= 256 {
			wb = 0
		}
		entries[i] = entry{w: wb, h: wb, size: uint32(len(p)), off: uint32(offset), bytes: p}
		offset += len(p)
	}
	for _, e := range entries {
		buf.WriteByte(e.w)
		buf.WriteByte(e.h)
		buf.WriteByte(0) // colors
		buf.WriteByte(0) // reserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // planes
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
		_ = binary.Write(&buf, binary.LittleEndian, e.size)
		_ = binary.Write(&buf, binary.LittleEndian, e.off)
	}
	for _, e := range entries {
		buf.Write(e.bytes)
	}
	return buf.Bytes()
}
