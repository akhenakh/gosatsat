package main

import (
	"fmt"
	"time"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func passesView() {
	passes := st.sortedPasses()
	Container(Attrs(Viewport, Pad(10), Gap(10)), func() {
		nextPassCard(passes)
		Container(Attrs(Grow(1), Expand, Clip, Corners(6), BorderWidth(1), BorderColor(0, 0, 80, 1)), func() {
			if len(passes) == 0 {
				emptyPasses()
				return
			}
			sel := Use[TableSelection]("passes-selection")
			table := []TableColumn[*Pass]{
				{
					Label: "Satellite", Width: 0, MinWidth: 160, Resizable: true,
					Cell: func(p *Pass) {
						Label(fmt.Sprintf("%s (%d)", p.Name, p.NoradID), MaxLines(1), TextEllipsis())
					},
					Less: func(a, b *Pass) bool { return a.Name < b.Name },
				},
				{
					Label: "AOS (local)", Width: 170, MinWidth: 140, DefaultDesc: false, Resizable: true,
					Cell: func(p *Pass) { Label(p.Details.AOS.Local().Format("Mon 02 Jan 15:04:05"), MaxLines(1), TextEllipsis()) },
					Less: func(a, b *Pass) bool { return a.Details.AOS.Before(b.Details.AOS) },
				},
				{
					Label: "Max el.", Width: 80, MinWidth: 64, Alignment: AlignEnd, Resizable: true,
					Cell: func(p *Pass) { Label(fmt.Sprintf("%.1f°", p.Details.MaxElevation), MaxLines(1), TextEllipsis()) },
					Less: func(a, b *Pass) bool { return a.Details.MaxElevation < b.Details.MaxElevation },
				},
				{
					Label: "Duration", Width: 90, MinWidth: 70, Alignment: AlignEnd, Resizable: true,
					Cell: func(p *Pass) { Label(p.Details.Duration.Truncate(time.Second).String(), MaxLines(1), TextEllipsis()) },
					Less: func(a, b *Pass) bool { return a.Details.Duration < b.Details.Duration },
				},
				{
					Label: "In", Width: 110, MinWidth: 80, Alignment: AlignEnd, Resizable: true,
					Cell: func(p *Pass) { Label(countdown(p.Details.AOS), MaxLines(1), TextEllipsis()) },
					Less: func(a, b *Pass) bool { return a.Details.AOS.Before(b.Details.AOS) },
				},
			}
			attrs := TableAttrs[*Pass]{
				RowHeight:         32,
				DefaultSortColumn: 1,
				Selection:         sel,
				OnRow: func(i int, p *Pass) {
					// SatSat-style row tinting: in-progress green, finished grey.
					// The table paints selection/hover; only tint unselected rows.
					if !sel.IsSelected(p) && !IsHovered() {
						switch {
						case !p.Details.AOS.After(st.now) && p.Details.LOS.After(st.now):
							ModAttrs(BackgroundVec(ToneFor(ToneSuccess).SoftBg))
						case p.Details.LOS.Before(st.now):
							ModAttrs(BackgroundVec(ToneFor(ToneNeutral).SoftBg))
						}
					}
					ContextMenu(func() {
						if MenuItem(IcoEye, "Open details") {
							st.openPassDetail(p)
						}
						MenuSeparator()
						if MenuItem(IcoCopy, "Copy satellite") {
							RequestTextCopy(fmt.Sprintf("%s (%d)", p.Name, p.NoradID))
							copiedToast(fmt.Sprintf("%s (%d)", p.Name, p.NoradID))
						}
						if MenuItem(IcoCopy, "Copy pass summary") {
							summary := passSummary(p)
							RequestTextCopy(summary)
							copiedToast(summary)
						}
						if MenuItem(IcoCopy, "Copy AOS time") {
							aos := p.Details.AOS.Local().Format("Mon 02 Jan 2006 15:04:05 MST")
							RequestTextCopy(aos)
							copiedToast(aos)
						}
					})
					if PressAction() {
						st.openPassDetail(p)
					}
				},
			}
			activated, ok := TableExt[*Pass]("passes-table", attrs, table, passes, func(p *Pass) any { return p })
			if ok && activated != nil {
				st.openPassDetail(activated)
			}
		})
	})
}

func passSummary(p *Pass) string {
	return fmt.Sprintf("%s (%d) — AOS %s, max %.1f°, duration %s",
		p.Name, p.NoradID,
		p.Details.AOS.Local().Format("Mon 02 Jan 2006 15:04:05 MST"),
		p.Details.MaxElevation,
		p.Details.Duration.Truncate(time.Second))
}

func emptyPasses() {
	Container(Attrs(Viewport, Center, Gap(8)), func() {
		if len(st.cfg.TrackedSats) == 0 {
			Label("No satellites tracked yet.", FontSize(15))
			Label("Open Preferences to choose which satellites to follow.", FontSize(13), muted())
			if Button(NoIcon, "Open Preferences") {
				st.openPrefs()
			}
			return
		}
		if st.fetching {
			Label("Computing passes…", FontSize(15))
			return
		}
		Label("No passes match your criteria in the next 72 hours.", FontSize(15))
		Label("Try lowering the minimum elevation in Preferences.", FontSize(13), muted())
	})
}

func nextPassCard(passes []*Pass) {
	var next *Pass
	for _, p := range passes {
		if p.Details.AOS.After(st.now) {
			next = p
			break
		}
	}
	Container(Attrs(Row, Expand, CrossMid, Gap(16), Pad2(14, 16), Corners(6), UseSurface(SurfacePanel)), func() {
		Icon(IcoCalendar, FontSize(26))
		if next == nil {
			Container(Attrs(Gap(2)), func() {
				Label("Upcoming passes", FontWeight(WeightBold))
				Label("Nothing scheduled in the current window.", FontSize(13), muted())
			})
			return
		}
		Container(Attrs(Gap(2)), func() {
			Label("Next pass", FontSize(12), muted())
			Label(fmt.Sprintf("%s — max %.1f°", next.Name, next.Details.MaxElevation), FontSize(17), FontWeight(WeightBold))
			Label(next.Details.AOS.Local().Format("Monday 02 Jan 2006 at 15:04:05 MST"), FontSize(13))
		})
		Filler(1)
		Container(Attrs(Gap(2), CrossAlign(AlignEnd)), func() {
			Label(countdown(next.Details.AOS), FontSize(17), FontWeight(WeightBold))
			Label(fmt.Sprintf("duration %s", next.Details.Duration.Truncate(time.Second)), FontSize(12), muted())
		})
	})
}

func countdown(t time.Time) string {
	d := t.Sub(st.now)
	if d <= 0 {
		if d > -15*time.Minute {
			return "now"
		}
		return "passed"
	}
	days := int(d.Hours()) / 24
	h := int(d.Hours()) % 24
	m := int(d.Minutes()) % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %02dh", days, h)
	case h > 0:
		return fmt.Sprintf("%dh %02dm", h, m)
	default:
		return fmt.Sprintf("%dm %02ds", m, int(d.Seconds())%60)
	}
}
