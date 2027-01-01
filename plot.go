package main

import (
	"math"

	. "go.hasen.dev/shirei"
)

// plotColors is the HSLA palette for the vector polar plots. It mirrors the
// historical SatSat look (light canvas, dashed rings, green→red pass path,
// blue live markers) and has matched light/dark variants.
type plotColors struct {
	bg, grid, cross, cardinal, text, dim Vec4
	pathStart, pathEnd                   Vec4
	marker, markerLabel                  Vec4
	aos, los, max                        Vec4
}

func plotColorsFor(dark bool) plotColors {
	if dark {
		return plotColors{
			bg:          Vec4{220, 25, 9, 1},
			grid:        Vec4{220, 15, 55, 1},
			cross:       Vec4{220, 15, 38, 1},
			cardinal:    Vec4{356, 85, 55, 1},
			text:        Vec4{220, 25, 90, 1},
			dim:         Vec4{220, 12, 65, 1},
			pathStart:   Vec4{120, 70, 50, 1},
			pathEnd:     Vec4{356, 80, 55, 1},
			marker:      Vec4{212, 85, 68, 1},
			markerLabel: Vec4{212, 85, 72, 1},
			aos:         Vec4{120, 70, 50, 1},
			los:         Vec4{356, 80, 55, 1},
			max:         Vec4{0, 0, 100, 1},
		}
	}
	return plotColors{
		bg:          Vec4{0, 0, 100, 1},
		grid:        Vec4{0, 0, 33, 1},
		cross:       Vec4{0, 0, 33, 1},
		cardinal:    Vec4{356, 100, 50, 1},
		text:        Vec4{220, 10, 15, 1},
		dim:         Vec4{220, 5, 45, 1},
		pathStart:   Vec4{120, 100, 40, 1},
		pathEnd:     Vec4{356, 82, 52, 1},
		marker:      Vec4{235, 100, 50, 1},
		markerLabel: Vec4{235, 100, 45, 1},
		aos:         Vec4{120, 100, 37, 1},
		los:         Vec4{356, 82, 50, 1},
		max:         Vec4{220, 10, 18, 1},
	}
}

func polarXY(cx, cy, radius, az, el float64) (float32, float32) {
	r := radius * (1 - el/90)
	if el < 0 {
		r = radius * (1 + math.Abs(el)/90)
	}
	a := az * math.Pi / 180
	return float32(cx + r*math.Sin(a)), float32(cy - r*math.Cos(a))
}

func lerpHSLA(a, b Vec4, t float64) Vec4 {
	dh := float64(b[0] - a[0])
	if dh > 180 {
		dh -= 360
	} else if dh < -180 {
		dh += 360
	}
	h := float64(a[0]) + dh*t
	for h < 0 {
		h += 360
	}
	for h >= 360 {
		h -= 360
	}
	lerp := func(x, y float32) float32 { return float32(float64(x)*(1-t) + float64(y)*t) }
	return Vec4{float32(h), lerp(a[1], b[1]), lerp(a[2], b[2]), lerp(a[3], b[3])}
}

// drawPolarGrid draws the SatSat polar grid: dashed rings at 1/3, 2/3 and the
// horizon, plus the crosshair. Cardinal letters are overlaid as UI labels.
func drawPolarGrid(c *VectorCanvas, size float32, col plotColors) {
	cx, cy := size/2, size/2
	radius := size/2 - 2
	var circle Path
	dash := []float32{2.5, 4}
	for i := 1; i <= 3; i++ {
		circle.Reset()
		circle.Circle(cx, cy, radius*float32(i)/3)
		c.StrokeExt(&circle, StrokeStyle{Width: 1, Color: col.grid, Dash: dash})
	}
	c.Line(0, cy, size, cy, 1, col.cross)
	c.Line(cx, 0, cx, size, 1, col.cross)
}

// plotCardinalLabels overlays N/S/E/W labels on a fixed-size polar plot.
func plotCardinalLabels(size float32, col plotColors) {
	cx, cy := size/2, size/2
	cardinal := func(text string, x, y float32) {
		Container(Attrs(Float(x, y), FixSize(24, 18), Center), func() {
			Label(text, FontSize(14), FontWeight(WeightBold), TextColorVec(col.cardinal))
		})
	}
	cardinal("N", cx-12, 4)
	cardinal("S", cx-12, size-22)
	cardinal("W", 2, cy-9)
	cardinal("E", size-26, cy-9)
}

// drawPassPlot draws a pass polar path and its AOS/LOS/max markers on c.
func drawPassPlot(c *VectorCanvas, p *Pass, size float32, col plotColors) {
	c.Clear(col.bg)
	if size < 80 || p == nil {
		return
	}
	drawPolarGrid(c, size, col)
	pts := p.DataPoints
	if len(pts) < 2 {
		return
	}
	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size)/2 - 2
	for i := 1; i < len(pts); i++ {
		a := pts[i-1]
		b := pts[i]
		t := float64(i) / float64(len(pts)-1)
		x0, y0 := polarXY(cx, cy, radius, a.Azimuth, a.Elevation)
		x1, y1 := polarXY(cx, cy, radius, b.Azimuth, b.Elevation)
		c.Line(x0, y0, x1, y1, 3, lerpHSLA(col.pathStart, col.pathEnd, t))
	}
	first, last := pts[0], pts[len(pts)-1]
	ax, ay := polarXY(cx, cy, radius, first.Azimuth, first.Elevation)
	lx, ly := polarXY(cx, cy, radius, last.Azimuth, last.Elevation)
	mx, my := polarXY(cx, cy, radius, p.Details.MaxElevationAz, p.Details.MaxElevation)
	c.FillCircle(ax, ay, 5, col.aos)
	c.FillCircle(lx, ly, 5, col.los)
	c.FillCircle(mx, my, 4, col.max)
}

// drawSkyPlot draws the live sky markers (blue × marks) on c.
func drawSkyPlot(c *VectorCanvas, entries []skyEntry, size float32, col plotColors) {
	c.Clear(col.bg)
	if size < 80 {
		return
	}
	drawPolarGrid(c, size, col)
	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size)/2 - 2
	for _, e := range entries {
		x, y := polarXY(cx, cy, radius, e.az, e.el)
		c.Line(x-4, y-4, x+4, y+4, 2, col.marker)
		c.Line(x-4, y+4, x+4, y-4, 2, col.marker)
	}
}
