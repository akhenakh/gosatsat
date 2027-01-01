package main

import (
	"fmt"
	"time"

	"github.com/akhenakh/sgp4"
	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func (s *State) openPassDetail(p *Pass) {
	s.selPass = p
	s.view = viewPassDetail
}

// openSatDetail opens the detail of the pass currently in progress for sat, or
// failing that the next upcoming pass. The detail view is pass-centric, so a
// satellite with no known pass is a no-op.
func (s *State) openSatDetail(sat *Sat) {
	if sat == nil {
		return
	}
	var next *Pass
	for _, p := range s.passes {
		if p.NoradID != sat.NoradID {
			continue
		}
		if !p.Details.AOS.After(s.now) && p.Details.LOS.After(s.now) {
			s.openPassDetail(p)
			return
		}
		if p.Details.AOS.After(s.now) && (next == nil || p.Details.AOS.Before(next.Details.AOS)) {
			next = p
		}
	}
	if next != nil {
		s.openPassDetail(next)
	}
}

func passDetailView() {
	p := st.selPass
	if p == nil {
		st.view = viewMain
		return
	}
	ensurePassData(p)
	Container(Attrs(Viewport), func() {
		Container(Attrs(Row, Expand, FixHeight(52), UseSurface(SurfaceToolbar), Pad2(0, 14), Gap(10), CrossMid), func() {
			if Button(IcoArrowLeft, "Back") {
				st.goBack()
			}
			TooltipFor(GetLastId(), "Back to passes (Esc)")
			Icon(IcoCalendar, FontSize(18))
			Label(fmt.Sprintf("%s (%d)", p.Name, p.NoradID), FontSize(17), FontWeight(WeightBold), MaxLines(1), TextEllipsis())
			Filler(1)
			Label(p.Details.AOS.Local().Format("Mon 02 Jan 2006 15:04:05 MST"), FontSize(12), muted())
		})
		Container(Attrs(Grow(1), Expand, Clip), func() {
			if GetContentWidth() >= 900 {
				Container(Attrs(Grow(1), Expand, Extrinsic, Clip, Pad(12)), func() {
					if st.detailSplit <= 0 {
						st.detailSplit = 0.42
					}
					SplitPaneExt(&st.detailSplit, SplitPaneAttrs{
						DefaultRatio: 0.42,
						MinFirst:     300,
						MinSecond:    380,
						SashSize:     10,
						DividerSize:  1,
					}, func() {
						detailPlotPane(p)
					}, func() {
						detailInfoPane(p)
					})
				})
				return
			}
			Container(Attrs(Viewport, Pad(16)), func() {
				ScrollOnInput()
				ScrollBars()
				avail := GetContentWidth()
				plotSize := avail
				if plotSize > 520 {
					plotSize = 520
				}
				Container(Attrs(Gap(18)), func() {
					Container(Attrs(Expand, Center), func() {
						passPlot(p, plotSize)
					})
					detailInfoSections(p)
				})
			})
		})
	})
}

func detailPlotPane(p *Pass) {
	Container(Attrs(UseSurface(SurfacePanel), Grow(1), Expand, Extrinsic, Clip, Corners(8), BorderWidth(1)), func() {
		Container(Attrs(Expand, Grow(1), Center, Pad(12)), func() {
			size := GetContentWidth()
			if h := GetContentHeight(); h < size {
				size = h
			}
			if size > 640 {
				size = 640
			}
			passPlot(p, size)
		})
	})
}

func detailInfoPane(p *Pass) {
	Container(Attrs(UseSurface(SurfacePanel), Grow(1), Expand, Extrinsic, Clip, Corners(8), BorderWidth(1)), func() {
		ScrollOnInput()
		ScrollBars()
		Container(Attrs(Expand, Pad(14), Gap(18)), func() {
			detailInfoSections(p)
		})
	})
}

func detailInfoSections(p *Pass) {
	factsGrid(p)
	transponderSection(p)
	dataPointSection(p)
}

// passPlot renders the polar pass plot with the vector canvas and overlays
// labels using the active UI font.
func passPlot(p *Pass, size float32) {
	if size < 120 || p == nil {
		return
	}
	ensurePassData(p)
	col := plotColorsFor(st.cfg.DarkMode)
	Container(Attrs(FixSize(size, size), Clip), func() {
		DrawCanvas(fmt.Sprintf("pass-plot-%d-%d", p.NoradID, p.Details.AOS.Unix()), Vec2{size, size}, func(c *VectorCanvas) {
			drawPassPlot(c, p, size, col)
		})
		if len(p.DataPoints) < 2 {
			Container(Attrs(Float(0, 0), FixSize(size, size), Center), func() {
				Label("No data points", FontSize(14), TextColorVec(col.text))
			})
		}
		Container(Attrs(Float(8, 6), MaxWidth(size-16), Clip), func() {
			Label(fmt.Sprintf("%s  max %.1f°", p.Name, p.Details.MaxElevation), FontSize(12), TextColorVec(col.text), MaxLines(1), TextEllipsis())
		})
		plotCardinalLabels(size, col)
		if len(p.DataPoints) >= 2 {
			first, last := p.DataPoints[0], p.DataPoints[len(p.DataPoints)-1]
			Container(Attrs(Float(8, size-20), MaxWidth(size-16), Clip), func() {
				Label("AOS "+first.Timestamp.Local().Format("15:04:05")+"   LOS "+last.Timestamp.Local().Format("15:04:05"),
					FontSize(11), TextColorVec(col.dim), MaxLines(1), TextEllipsis())
			})
		}
	})
}

func fact(label, value string) {
	Container(Attrs(Expand, Gap(2), Pad(10), Corners(6), UseSurface(SurfacePanel)), func() {
		ContextMenu(func() {
			if MenuItem(IcoCopy, "Copy "+label) {
				RequestTextCopy(value)
				copiedToast(value)
			}
		})
		Label(label, FontSize(11), muted())
		SelectableText(value, FontSize(15), FontWeight(WeightSemibold))
	})
}

func factsGrid(p *Pass) {
	sectionHeader("Pass details")
	facts := []struct{ label, value string }{
		{"AOS (local)", p.Details.AOS.Local().Format("15:04:05")},
		{"Max elevation", fmt.Sprintf("%.1f°", p.Details.MaxElevation)},
		{"LOS (local)", p.Details.LOS.Local().Format("15:04:05")},
		{"Duration", p.Details.Duration.Truncate(time.Second).String()},
		{"AOS azimuth", fmt.Sprintf("%.1f°", p.Details.AOSAzimuth)},
		{"Max azimuth", fmt.Sprintf("%.1f°", p.Details.MaxElevationAz)},
		{"LOS azimuth", fmt.Sprintf("%.1f°", p.Details.LOSAzimuth)},
		{"Range at AOS", fmt.Sprintf("%.0f km", p.Details.AOSObservation.LookAngles.Range)},
	}
	cols := 4
	if GetContentWidth() < 560 {
		cols = 2
	}
	Container(Attrs(Expand, Grid(cols), GridGap(10, 10)), func() {
		for _, f := range facts {
			fact(f.label, f.value)
		}
	})
}

type freqFactItem struct {
	label string
	value string
}

func transponderFactItems(tp Transponder, aosRate, losRate float64) []freqFactItem {
	items := []freqFactItem{
		{"Uplink (nominal)", tp.Uplink},
		{"Uplink TX @AOS", formatFrequency(uplinkCorrection(parseFrequencyMHz(tp.Uplink), aosRate))},
		{"Uplink TX @LOS", formatFrequency(uplinkCorrection(parseFrequencyMHz(tp.Uplink), losRate))},
		{"Downlink (nominal)", tp.Downlink},
		{"Downlink RX @AOS", formatFrequency(calculateDopplerShift(parseFrequencyMHz(tp.Downlink), aosRate))},
		{"Downlink RX @LOS", formatFrequency(calculateDopplerShift(parseFrequencyMHz(tp.Downlink), losRate))},
	}
	if tp.Beacon != "" {
		items = append(items,
			freqFactItem{"Beacon (nominal)", tp.Beacon},
			freqFactItem{"Beacon RX @AOS", formatFrequency(calculateDopplerShift(parseFrequencyMHz(tp.Beacon), aosRate))},
			freqFactItem{"Beacon RX @LOS", formatFrequency(calculateDopplerShift(parseFrequencyMHz(tp.Beacon), losRate))},
		)
	}
	return items
}

func transponderSummary(tp Transponder, facts []freqFactItem) string {
	out := tp.Mode
	if tp.Callsign != "" {
		out += " " + tp.Callsign
	}
	if out != "" {
		out += "\n"
	}
	for i, f := range facts {
		if i > 0 {
			out += "\n"
		}
		out += f.label + ": " + f.value
	}
	return out
}

func transponderSection(p *Pass) {
	sat := st.sats[p.NoradID]
	sectionHeader("Transponder frequencies (with Doppler)")
	if sat == nil || len(sat.Transponders) == 0 {
		Label("No transponder information available for this satellite.", FontSize(13), muted())
		return
	}
	aosRate := p.Details.AOSObservation.LookAngles.RangeRate
	losRate := p.Details.LOSObservation.LookAngles.RangeRate
	Container(Attrs(Expand, Gap(8)), func() {
		for i := range sat.Transponders {
			tp := sat.Transponders[i]
			facts := transponderFactItems(tp, aosRate, losRate)
			ContainerWithKey(fmt.Sprintf("tp-%d-%d", p.NoradID, i), Attrs(Expand, Gap(6), Pad(12), Corners(6), UseSurface(SurfacePanel)), func() {
				ContextMenu(func() {
					if MenuItem(IcoCopy, "Copy transponder frequencies") {
						summary := transponderSummary(tp, facts)
						RequestTextCopy(summary)
						copiedToast(tp.Mode + " frequencies")
					}
					MenuSeparator()
					for _, f := range facts {
						if MenuItem(IcoCopy, "Copy "+f.label) {
							RequestTextCopy(f.value)
							copiedToast(f.value)
						}
					}
				})
				Container(Attrs(Row, CrossMid, Gap(10)), func() {
					Label(tp.Mode, FontWeight(WeightBold))
					if tp.Callsign != "" {
						Label(tp.Callsign, FontSize(12), muted())
					}
					Filler(1)
					Label(tp.Status, FontSize(11), MaxLines(1), TextEllipsis())
				})
				Container(Attrs(Row, Wrap, Expand, Gap(14)), func() {
					for _, f := range facts {
						freqFact(f.label, f.value)
					}
				})
			})
		}
	})
}

func freqFact(label, value string) {
	Container(Attrs(Gap(1), MinWidth(150)), func() {
		Tooltip(label + ": " + value)
		Label(label, FontSize(11), muted())
		SelectableText(value, FontSize(13), FontWeight(WeightSemibold))
	})
}

func dataPointSection(p *Pass) {
	sectionHeader(fmt.Sprintf("Pass data points (%d)", len(p.DataPoints)))
	if len(p.DataPoints) == 0 {
		Label("No sampled data points.", FontSize(13), muted())
		return
	}
	Container(Attrs(FixHeight(240), Expand, Clip, Corners(6), BorderWidth(1), BorderColor(0, 0, 80, 1)), func() {
		pts := p.DataPoints
		mono := func(text string) {
			Label(text, FontSize(12), Fonts(Monospace...), MaxLines(1), TextEllipsis())
		}
		columns := []TableColumn[sgp4.PassDataPoint]{
			{
				Label: "Time", Width: 140, MinWidth: 110, Resizable: true,
				Cell: func(pt sgp4.PassDataPoint) { mono(pt.Timestamp.Local().Format("15:04:05.000")) },
				Less: func(a, b sgp4.PassDataPoint) bool { return a.Timestamp.Before(b.Timestamp) },
			},
			{
				Label: "Azimuth", Width: 100, MinWidth: 80, Alignment: AlignEnd, Resizable: true,
				Cell: func(pt sgp4.PassDataPoint) { mono(fmt.Sprintf("%.2f°", pt.Azimuth)) },
				Less: func(a, b sgp4.PassDataPoint) bool { return a.Azimuth < b.Azimuth },
			},
			{
				Label: "Elevation", Width: 100, MinWidth: 80, Alignment: AlignEnd, Resizable: true,
				Cell: func(pt sgp4.PassDataPoint) { mono(fmt.Sprintf("%.2f°", pt.Elevation)) },
				Less: func(a, b sgp4.PassDataPoint) bool { return a.Elevation < b.Elevation },
			},
			{
				Label: "Range", Width: 110, MinWidth: 90, Alignment: AlignEnd, Resizable: true,
				Cell: func(pt sgp4.PassDataPoint) { mono(fmt.Sprintf("%.1f km", pt.Range)) },
				Less: func(a, b sgp4.PassDataPoint) bool { return a.Range < b.Range },
			},
			{
				Label: "Range rate", Width: 120, MinWidth: 95, Alignment: AlignEnd, Resizable: true,
				Cell: func(pt sgp4.PassDataPoint) { mono(fmt.Sprintf("%.3f km/s", pt.RangeRate)) },
				Less: func(a, b sgp4.PassDataPoint) bool { return a.RangeRate < b.RangeRate },
			},
		}
		TableExt("pass-points", TableAttrs[sgp4.PassDataPoint]{
			RowHeight:         22,
			DefaultSortColumn: 0,
			OnRow: func(i int, pt sgp4.PassDataPoint) {
				rowText := fmt.Sprintf("%s  az %.2f°  el %.2f°  %.1f km  %.3f km/s",
					pt.Timestamp.Local().Format("15:04:05.000"), pt.Azimuth, pt.Elevation, pt.Range, pt.RangeRate)
				ContextMenu(func() {
					if MenuItem(IcoCopy, "Copy data point") {
						RequestTextCopy(rowText)
						copiedToast(rowText)
					}
				})
			},
		}, columns, pts, func(pt sgp4.PassDataPoint) any { return pt.Timestamp.UnixNano() })
	})
}
