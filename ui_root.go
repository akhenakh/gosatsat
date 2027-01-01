package main

import (
	"fmt"

	. "go.hasen.dev/shirei"
	app "go.hasen.dev/shirei/app"
	. "go.hasen.dev/shirei/widgets"
)

// RootView is the single frame function passed to app.Run.
func RootView() {
	SetDarkMode(st.cfg.DarkMode)
	ModAttrs(UseSurface(SurfaceCanvas))

	// Standard quit shortcuts: Ctrl+Q and Meta/Cmd+Q.
	if isQuitCombo(ActiveCombo()) {
		app.Quit()
	}

	// Escape goes back: it closes the top of the view stack, matching the
	// Back buttons (detail view, preferences).
	if GetFrameInput().Key == KeyEscape {
		st.goBack()
	}

	switch st.view {
	case viewLoading:
		loadingView()
	case viewOnboarding:
		onboardingView()
	case viewPrefs:
		prefsView()
	case viewPassDetail:
		passDetailView()
	default:
		mainView()
	}
}

// isQuitCombo reports whether c is the standard quit shortcut: Q held with
// Ctrl (Linux/Windows), Meta/Super (Linux), or Cmd (macOS).
func isQuitCombo(c KeyCombo) bool {
	return c.Key == KeyQ && c.Mod&(ModCtrl|ModCmd|ModSuper) != 0
}

// goBack closes the top of the view stack, mirroring the Back button. It
// reports whether a view was closed or a confirmation was opened.
func (s *State) goBack() bool {
	switch s.view {
	case viewPassDetail:
		s.selPass = nil
		s.view = viewMain
		return true
	case viewPrefs:
		if s.prefsDirty() {
			if s.prefs != nil {
				s.prefs.confirmClose = true
			}
			return true
		}
		s.prefs = nil
		s.view = viewMain
		return true
	}
	return false
}

func loadingView() {
	Container(Attrs(Viewport, Center, Gap(12)), func() {
		ImageExt(app.ResourcePath("sat_picto.png"), Vec2{150, 96}, ImageAttrs{Fit: ImageFitContain})
		Label("SatSat", FontSize(26), FontWeight(WeightBold))
		SpinnerExt(SpinnerAttrs{Size: 18, Label: "Fetching orbital data…"})
	})
}

func mainView() {
	Container(Attrs(Viewport), func() {
		headerBar()
		tabBar()
		Container(Attrs(Grow(1), Expand, Clip), func() {
			switch st.tab {
			case tabMap:
				mapView()
			case tabSky:
				skyView()
			default:
				passesView()
			}
		})
		statusBar()
	})
}

func headerBar() {
	Container(Attrs(Row, Expand, FixHeight(52), UseSurface(SurfaceToolbar), Pad2(0, 14), Gap(12), CrossMid, Clip), func() {
		ImageExt(app.ResourcePath("sat_picto.png"), Vec2{42, 28}, ImageAttrs{Fit: ImageFitContain})
		Label("SatSat", FontSize(17), FontWeight(WeightBold))
		Label("•", TextColor(0, 0, 100, 0.5))
		Icon(IcoMapPin, FontSize(15))
		Container(Attrs(Shrink(1), Clip), func() {
			Tooltip(st.locationName())
			Label(st.locationName(), MaxLines(1), TextEllipsis())
		})
		Filler(1)
		if st.fetching {
			if st.fromCache {
				SpinnerExt(SpinnerAttrs{Size: 13, Label: "cached · refreshing…"})
			} else {
				SpinnerExt(SpinnerAttrs{Size: 13, Label: "refreshing…"})
			}
		} else if !st.lastFetch.IsZero() {
			Label("updated "+st.lastFetch.Local().Format("15:04"), FontSize(12), TextColor(0, 0, 100, 0.7))
		}
		if Button(IcoRefreshCw, "Refresh") {
			requestRefresh()
		}
		TooltipFor(GetLastId(), "Refresh orbital and transponder data (rate-limited)")
		if Button(IcoSettings, "Settings") {
			st.openPrefs()
		}
		TooltipFor(GetLastId(), "Open preferences")
	})
}

func tabBar() {
	TabStrip(func() {
		if TabItemExt(tabPasses, "Calendar", st.tab == tabPasses, TabItemAttrs{Icon: IcoCalendar}, nil) {
			st.tab = tabPasses
		}
		if TabItemExt(tabMap, "Map", st.tab == tabMap, TabItemAttrs{Icon: IcoMap}, nil) {
			st.tab = tabMap
		}
		if TabItemExt(tabSky, "Live", st.tab == tabSky, TabItemAttrs{Icon: IcoRadar}, nil) {
			st.tab = tabSky
		}
	}, func() {
		Badge(NoIcon, fmt.Sprintf("%d tracked", len(st.cfg.TrackedSats)), ToneNeutral)
	})
}

func statusBar() {
	Container(Attrs(Row, Expand, FixHeight(28), UseSurface(SurfacePanel), Pad2(0, 14), Gap(14), CrossMid, Clip), func() {
		var status string
		var style TextStyleFn
		switch {
		case st.fetching:
			if st.fromCache {
				status = "Using cached elements while refreshing…"
			} else {
				status = "Fetching TLEs and transponders…"
			}
		case len(st.fetchErrs) > 0:
			status = fmt.Sprintf("%d source error(s): %s", len(st.fetchErrs), st.fetchErrs[0])
			style = warnText()
		case st.cfgWarn != "":
			status = st.cfgWarn
			style = warnText()
		case st.fetchNotice != "":
			status = st.fetchNotice
			style = muted()
		case !st.lastFetch.IsZero():
			status = fmt.Sprintf("Data OK · %d satellites", len(st.sats))
		default:
			status = "Waiting for data…"
		}
		Container(Attrs(Shrink(1), Clip), func() {
			Tooltip(status)
			if style != nil {
				Label(status, FontSize(12), style, MaxLines(1), TextEllipsis())
			} else {
				Label(status, FontSize(12), MaxLines(1), TextEllipsis())
			}
		})
		Filler(1)
		Label(fmt.Sprintf("Min elevation %.0f°", st.cfg.MinElevation), FontSize(12))
		Label(st.now.Local().Format("Mon 02 Jan 15:04:05"), FontSize(12))
	})
}

func copiedToast(what string) {
	Toast(IcoCopy, "Copied", what)
}

func sectionHeader(title string) {
	Container(Attrs(Row, Expand, CrossMid, Gap(8), Pad2(8, 0)), func() {
		Label(title, FontSize(14), FontWeight(WeightBold))
		Element(Attrs(Grow(1), FixHeight(1), BackgroundVec(CurrentColorScheme.Divider)))
	})
}
