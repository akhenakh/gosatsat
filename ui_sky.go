package main

import (
	"fmt"
	"time"

	"github.com/akhenakh/sgp4"
	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

type skyEntry struct {
	sat    *Sat
	az, el float64
	rng    float64
}

func skyView() {
	entries := visibleSatellites(st.location(), st.trackedSats(), st.now)
	Container(Attrs(Viewport), func() {
		Container(Attrs(Row, Expand, FixHeight(40), UseSurface(SurfacePanel), Pad2(0, 12), Gap(8), CrossMid), func() {
			Icon(IcoRadar, FontSize(18))
			Label("Live sky", FontWeight(WeightBold))
			Label(fmt.Sprintf("%d above horizon at %s", len(entries), st.now.Local().Format("15:04:05")), FontSize(12), muted())
			Filler(1)
			Label(st.locationName(), FontSize(12), MaxLines(1), TextEllipsis())
		})
		Container(Attrs(Grow(1), Expand, Extrinsic, Clip, Pad(10)), func() {
			if st.skySplit <= 0 {
				st.skySplit = 0.56
			}
			SplitPaneExt(&st.skySplit, SplitPaneAttrs{
				DefaultRatio: 0.56,
				MinFirst:     180,
				MinSecond:    180,
				SashSize:     10,
				DividerSize:  1,
			}, func() {
				skyPlotPane(entries)
			}, func() {
				skyListPane(entries)
			})
		})
	})
}

func skyPlotPane(entries []skyEntry) {
	Container(Attrs(UseSurface(SurfacePanel), Grow(1), Expand, Extrinsic, Clip, Corners(8), BorderWidth(1)), func() {
		Container(Attrs(Expand, Grow(1), Center, Pad(10)), func() {
			size := GetContentWidth()
			if h := GetContentHeight(); h < size {
				size = h
			}
			if size > 720 {
				size = 720
			}
			skyPlot(entries, size)
		})
	})
}

func skyPlot(entries []skyEntry, size float32) {
	if size < 120 {
		return
	}
	col := plotColorsFor(st.cfg.DarkMode)
	Container(Attrs(FixSize(size, size), Clip), func() {
		DrawCanvas("sky-plot", Vec2{size, size}, func(c *VectorCanvas) {
			drawSkyPlot(c, entries, size, col)
		})
		plotCardinalLabels(size, col)
		Container(Attrs(Float(8, 6), MaxWidth(size-16), Clip), func() {
			noun := "satellites"
			if len(entries) == 1 {
				noun = "satellite"
			}
			Label(fmt.Sprintf("%d %s above horizon", len(entries), noun), FontSize(12), TextColorVec(col.text), MaxLines(1), TextEllipsis())
		})
		Container(Attrs(Float(8, size-20), MaxWidth(size-16), Clip), func() {
			Label("Azimuth / Elevation at "+st.now.Local().Format("15:04:05"), FontSize(11), TextColorVec(col.dim), MaxLines(1), TextEllipsis())
		})
		cx, cy := float64(size)/2, float64(size)/2
		radius := float64(size)/2 - 2
		for _, e := range entries {
			x, y := polarXY(cx, cy, radius, e.az, e.el)
			est := float32(len([]rune(e.sat.Name)))*6.2 + 4
			lx := x + 8
			if lx+est > size-4 {
				lx = x - 8 - est
			}
			if lx < 4 {
				lx = 4
			}
			ly := y - 6
			if ly < 24 {
				ly = 24
			}
			if ly > size-28 {
				ly = size - 28
			}
			ContainerWithKey(e.sat, Attrs(Float(lx, ly), Cursor(CursorPointer)), func() {
				Tooltip(fmt.Sprintf("%s: az %.0f° · el %.1f° · %.0f km", e.sat.Name, e.az, e.el, e.rng))
				if PressAction() {
					st.openSatDetail(e.sat)
				}
				Label(e.sat.Name, FontSize(11), TextColorVec(col.markerLabel), MaxLines(1))
			})
		}
	})
}

func skyListPane(entries []skyEntry) {
	Container(Attrs(UseSurface(SurfacePanel), Grow(1), Expand, Extrinsic, Clip, Corners(8), BorderWidth(1)), func() {
		ScrollOnInput()
		ScrollBars()
		Container(Attrs(Expand, Pad(6)), func() {
			if len(entries) == 0 {
				Label("No tracked satellite is above the horizon right now.", FontSize(13), muted())
				return
			}
			for _, e := range entries {
				ContainerWithKey(e.sat, Attrs(Row, Expand, FixHeight(44), CrossMid, Gap(8), Pad2(4, 6), Corners(4), Cursor(CursorPointer)), func() {
					if IsHovered() {
						ModAttrs(Background(223, 40, 95, 1))
					}
					if PressAction() {
						st.openSatDetail(e.sat)
					}
					drawElevationBadge(e.el)
					Container(Attrs(Grow(1), Gap(1)), func() {
						Label(e.sat.Name, FontSize(13), FontWeight(WeightSemibold), MaxLines(1), TextEllipsis())
						Label(fmt.Sprintf("az %.0f° · el %.1f° · %.0f km", e.az, e.el, e.rng), FontSize(11), muted())
					})
				})
			}
		})
	})
}

func drawElevationBadge(el float64) {
	Container(Attrs(FixSize(34, 34), Corners(17), Center, Background(230, 55, 46, 1)), func() {
		Tooltip(fmt.Sprintf("Elevation %.1f° above horizon", el))
		Label(fmt.Sprintf("%.0f°", el), FontSize(11), FontWeight(WeightBold), TextColor(0, 0, 100, 1))
	})
}

// visibleSatellites returns the tracked satellites above the horizon at now.
//
// sgp4 derives Greenwich sidereal time (and therefore the observer's
// Earth-fixed position) from the wall-clock fields of the time it is given, so
// it must receive UTC. Passing a local time rotates the observer by the local
// UTC offset and reports the wrong satellites; normalize here at the boundary.
func visibleSatellites(loc sgp4.Location, sats []*Sat, now time.Time) []skyEntry {
	now = now.UTC()
	var out []skyEntry
	for _, sat := range sats {
		if sat.TLE == nil {
			continue
		}
		eci, err := sat.TLE.FindPositionAtTime(now)
		if err != nil {
			continue
		}
		sv := &sgp4.StateVector{
			X: eci.Position.X, Y: eci.Position.Y, Z: eci.Position.Z,
			VX: eci.Velocity.X, VY: eci.Velocity.Y, VZ: eci.Velocity.Z,
		}
		obs, err := sv.GetLookAngle(&loc, now)
		if err != nil {
			continue
		}
		if obs.LookAngles.Elevation < 0 {
			continue
		}
		out = append(out, skyEntry{sat: sat, az: obs.LookAngles.Azimuth, el: obs.LookAngles.Elevation, rng: obs.LookAngles.Range})
	}
	return out
}
