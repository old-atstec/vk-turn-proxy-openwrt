// Package art draws VK TURN's mark — a filled disc with a white ring and a
// dot of the disc's colour in the middle — at any size: the tray's icons
// (the colour tells the phase) and the exe's own icon (tools/winicon).
package art

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// Connected is the tray's "connected" green, and the exe's icon.
var Connected = color.RGBA{0x22, 0xa8, 0x5a, 0xff}

// The mark on a 32-unit grid: the disc's radius, the white ring's outer and
// inner radii (inside the inner one, the disc's colour again).
const (
	grid  = 32.0
	outer = 15.5
	ringO = 9.0
	ringI = 5.0
)

// Disc draws the mark n×n, each pixel 4×4 times over, so its edges are
// smooth at 256 as at 16.
func Disc(n int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	const ss = 4
	scale := grid / float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var inC, inW int
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					dx := (float64(x)+(float64(sx)+0.5)/ss)*scale - grid/2
					dy := (float64(y)+(float64(sy)+0.5)/ss)*scale - grid/2
					d := dx*dx + dy*dy
					switch {
					case d > outer*outer:
					case d >= ringO*ringO || d <= ringI*ringI:
						inC++
					default:
						inW++
					}
				}
			}
			if inC+inW == 0 {
				continue
			}
			// Straight (not premultiplied) colour over the covered part.
			cov := inC + inW
			mix := func(a uint8) uint8 { return uint8((int(a)*inC + 0xff*inW) / cov) }
			img.SetRGBA(x, y, color.RGBA{mix(c.R), mix(c.G), mix(c.B), uint8(0xff * cov / (ss * ss))})
		}
	}
	// image.RGBA is premultiplied: convert what was set as straight colour.
	for i := 0; i < len(img.Pix); i += 4 {
		a := uint32(img.Pix[i+3])
		for j := 0; j < 3; j++ {
			img.Pix[i+j] = uint8(uint32(img.Pix[i+j]) * a / 0xff)
		}
	}
	return img
}

// PNG is Disc encoded — what an .ico entry and CreateIconFromResourceEx
// take.
func PNG(n int, c color.RGBA) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, Disc(n, c))
	return buf.Bytes()
}
