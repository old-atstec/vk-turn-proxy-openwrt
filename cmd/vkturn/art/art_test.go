package art

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func TestTheMarkAtEverySize(t *testing.T) {
	for _, n := range []int{16, 32, 48, 256} {
		img := Disc(n, Connected)
		at := func(fx, fy float64) color.RGBA { return img.RGBAAt(int(fx*float64(n)), int(fy*float64(n))) }
		if c := at(0.5, 0.5); c != Connected {
			t.Errorf("%d: the centre is %v", n, c)
		}
		if c := at(0.5, 0.5-7.0/32); c != (color.RGBA{0xff, 0xff, 0xff, 0xff}) {
			t.Errorf("%d: the ring is %v", n, c)
		}
		if c := at(0.5, 0.5-12.0/32); c != Connected {
			t.Errorf("%d: the disc is %v", n, c)
		}
		if c := at(0, 0); c.A != 0 {
			t.Errorf("%d: the corner is %v", n, c)
		}
		// An edge pixel is partly covered: smooth, not a step.
		y := 0
		for y < n && img.RGBAAt(n/2+n/8, y).A == 0 {
			y++
		}
		if edge := img.RGBAAt(n/2+n/8, y); n >= 32 && edge.A == 0xff {
			t.Errorf("%d: the top edge is %v — not anti-aliased", n, edge)
		}
		back, err := png.Decode(bytes.NewReader(PNG(n, Connected)))
		if err != nil || back.Bounds().Dx() != n {
			t.Fatalf("%d: PNG: %v", n, err)
		}
	}
}
