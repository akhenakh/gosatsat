package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

const (
	prefsSectionLocation = iota
	prefsSectionSatellites
	prefsSectionElevation
	prefsSectionSources
	prefsSectionAppearance
)

// openPrefs builds an editable draft from the current configuration.
func (s *State) openPrefs() {
	d := &prefsDraft{
		minElevation:  s.cfg.MinElevation,
		refreshHours:  s.cfg.RefreshHours,
		darkMode:      s.cfg.DarkMode,
		notifications: s.cfg.notifyEnabled(),
		tleSources:    append([]string(nil), s.cfg.TleSources...),
		xpSources:     append([]string(nil), s.cfg.TransponderSources...),
		tracked:       map[int]bool{},
	}
	for _, id := range s.cfg.TrackedSats {
		d.tracked[id] = true
	}
	if s.cfg.Location != nil {
		d.locationName = s.cfg.Location.Name
		d.lat = strconv.FormatFloat(s.cfg.Location.Lat, 'f', 5, 64)
		d.lng = strconv.FormatFloat(s.cfg.Location.Lng, 'f', 5, 64)
		d.alt = strconv.FormatFloat(s.cfg.Location.Alt, 'f', 0, 64)
	} else {
		d.lat, d.lng, d.alt = "0", "0", "0"
	}
	d.snapshot = prefsFingerprint(d)
	s.prefs = d
	s.view = viewPrefs
}

func prefsFingerprint(d *prefsDraft) string {
	ids := make([]int, 0, len(d.tracked))
	for id, on := range d.tracked {
		if on {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	return fmt.Sprintf("%q|%q|%q|%q|%.2f|%q|%q|%d|%t|%t|%v",
		d.locationName, d.lat, d.lng, d.alt, d.minElevation,
		strings.Join(d.tleSources, "\x00"), strings.Join(d.xpSources, "\x00"),
		d.refreshHours, d.darkMode, d.notifications, ids)
}

func (s *State) prefsDirty() bool {
	if s.prefs == nil {
		return false
	}
	return prefsFingerprint(s.prefs) != s.prefs.snapshot
}

func searchInputAttrs(placeholder string) TextInputAttrs {
	a := DefaultTextInputAttrs()
	a.Placeholder = placeholder
	a.NoAutoFocus = true
	a.Clearable = true
	a.Prefix = func() { Icon(IcoSearch, FontSize(13)) }
	return a
}

func coordError(raw string, lo, hi float64, name string) string {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return name + " must be a number."
	}
	if v < lo || v > hi {
		return fmt.Sprintf("%s must be between %g and %g.", name, lo, hi)
	}
	return ""
}

func altitudeError(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if _, err := strconv.ParseFloat(raw, 64); err != nil {
		return "Altitude must be a number."
	}
	return ""
}

func (s *State) savePrefs() {
	d := s.prefs
	if d == nil {
		return
	}
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(d.lat), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(d.lng), 64)
	alt, err3 := strconv.ParseFloat(strings.TrimSpace(d.alt), 64)
	if err1 != nil || err2 != nil {
		d.err = "Latitude and longitude must be numbers."
		return
	}
	if err3 != nil {
		alt = 0
	}
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		d.err = "Latitude must be -90..90 and longitude -180..180."
		return
	}
	if altitudeError(d.alt) != "" {
		d.err = "Altitude must be a number."
		return
	}

	tracked := make([]int, 0, len(d.tracked))
	for id, on := range d.tracked {
		if on {
			tracked = append(tracked, id)
		}
	}
	if len(tracked) > maxTrackedSats {
		d.err = fmt.Sprintf("You can track at most %d satellites (%d selected).", maxTrackedSats, len(tracked))
		return
	}
	sort.Ints(tracked)

	s.cfg.Location = &LocationConfig{Name: d.locationName, Lat: lat, Lng: lng, Alt: alt}
	s.cfg.MinElevation = d.minElevation
	s.cfg.RefreshHours = d.refreshHours
	s.cfg.DarkMode = d.darkMode
	s.cfg.Notifications = boolPtr(d.notifications)
	s.cfg.TleSources = nonEmpty(d.tleSources)
	s.cfg.TransponderSources = nonEmpty(d.xpSources)
	s.cfg.TrackedSats = tracked

	if err := saveConfig(s.cfg); err != nil {
		d.err = err.Error()
		d.alert = err.Error()
		d.alertOpen = true
		return
	}
	s.prefs = nil
	s.view = viewMain
	recomputePasses()
	// Saving may change the source URLs, so ask for a refresh — through the
	// same CelesTrak minimum-interval guard as the Refresh button, so repeated
	// saves cannot hammer the endpoint.
	requestRefresh()
}

func nonEmpty(in []string) []string {
	out := in[:0]
	for _, s := range in {
		if strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func prefsView() {
	if st.prefs == nil {
		st.openPrefs()
	}
	d := st.prefs
	latErr := coordError(d.lat, -90, 90, "Latitude")
	lngErr := coordError(d.lng, -180, 180, "Longitude")
	altErr := altitudeError(d.alt)
	formInvalid := latErr != "" || lngErr != "" || altErr != ""

	Container(Attrs(Viewport), func() {
		Container(Attrs(Row, Expand, FixHeight(52), UseSurface(SurfaceToolbar), Pad2(0, 14), Gap(10), CrossMid), func() {
			if Button(IcoArrowLeft, "Back") {
				st.goBack()
			}
			TooltipFor(GetLastId(), "Back (Esc)")
			Label("Preferences", FontSize(17), FontWeight(WeightBold))
			Filler(1)
			if d.err != "" {
				Label(d.err, FontSize(12), warnText(), MaxLines(1), TextEllipsis())
			}
			NextButtonType(ButtonPrimary)
			NextButtonDisabled(formInvalid)
			if Button(IcoSave, "Save") {
				st.savePrefs()
			}
			TooltipFor(GetLastId(), "Save preferences")
		})
		Container(Attrs(Row, Grow(1), Expand, Extrinsic, Clip), func() {
			prefsSidebar(d)
			Container(Attrs(Grow(1), Expand, Extrinsic, Clip), func() {
				Container(Attrs(Viewport, Pad(22)), func() {
					ScrollOnInput()
					ScrollBars()
					switch d.section {
					case prefsSectionSatellites:
						trackingSection(d)
					case prefsSectionElevation:
						elevationSection(d)
					case prefsSectionSources:
						sourcesSection(d)
					case prefsSectionAppearance:
						appearanceSection(d)
					default:
						locationSection(d, latErr, lngErr, altErr)
					}
				})
			})
		})
		if ConfirmDialogExt(&d.confirmClose, "Discard changes?", "Your unsaved preference changes will be lost.", DialogAttrs{
			Tone:         ToneWarning,
			ConfirmLabel: "Discard",
			CancelLabel:  "Keep editing",
		}) {
			st.prefs = nil
			st.view = viewMain
		}
		if d.alert != "" {
			AlertDialogExt(&d.alertOpen, "Could not save preferences", d.alert, DialogAttrs{Tone: ToneDanger})
		}
	})
}

func prefsSidebar(d *prefsDraft) {
	NavListExt(NavListAttrs{
		Width: 220,
		Header: func() {
			Container(Attrs(Gap(2)), func() {
				Label("Configuration", FontSize(12), FontWeight(WeightSemibold))
				Label(st.locationName(), FontSize(11), muted(), MaxLines(1), TextEllipsis())
			})
		},
		Footer: func() {
			if st.prefsDirty() {
				Badge(NoIcon, "Unsaved changes", ToneWarning)
			} else {
				Label("Changes apply on Save", FontSize(11), muted(), MaxLines(1), TextEllipsis())
			}
		},
	}, func() {
		NavSection("Setup")
		prefsNavItem(d, prefsSectionLocation, IcoMapPin, "Location", nil)
		prefsNavItem(d, prefsSectionSatellites, IcoSatellite, "Satellites", func() {
			Badge(NoIcon, fmt.Sprintf("%d", countTrue(d.tracked)), ToneNeutral)
		})
		prefsNavItem(d, prefsSectionElevation, IcoSliders, "Elevation", func() {
			Label(fmt.Sprintf("%.0f°", d.minElevation), FontSize(11), muted())
		})
		NavSection("Data")
		prefsNavItem(d, prefsSectionSources, IcoDatabase, "Sources", func() {
			Label(fmt.Sprintf("%d", len(d.tleSources)+len(d.xpSources)), FontSize(11), muted())
		})
		NavSection("Application")
		prefsNavItem(d, prefsSectionAppearance, IcoPalette, "Appearance", nil)
	})
}

func prefsNavItem(d *prefsDraft, section int, icon IconGlyph, label string, trailing func()) {
	if NavItemExt(section, label, d.section == section, NavItemAttrs{Icon: icon, Trailing: trailing}) {
		d.section = section
	}
}

func locationSection(d *prefsDraft, latErr, lngErr, altErr string) {
	sectionHeader("Location")
	Container(Attrs(Expand, Gap(8)), func() {
		Container(Attrs(Row, Gap(8), CrossMid), func() {
			Container(Attrs(Grow(1)), func() {
				a := searchInputAttrs("Search a city…")
				TextInputExt(&d.cityQuery, a)
			})
			if d.locationName != "" {
				Label("current: "+d.locationName, FontSize(12), muted(), MaxLines(1), TextEllipsis())
			}
		})
		if q := strings.TrimSpace(d.cityQuery); q != "" {
			matches := matchCities(q)
			Container(Attrs(Gap(2)), func() {
				for _, c := range matches {
					if clickableRow(cityLabel(c)) {
						d.locationName = cityLabel(c)
						d.lat = strconv.FormatFloat(c.Lat, 'f', 5, 64)
						d.lng = strconv.FormatFloat(c.Lng, 'f', 5, 64)
						d.alt = strconv.FormatFloat(c.Alt, 'f', 0, 64)
						d.cityQuery = ""
					}
				}
			})
		}
		Container(Attrs(Row, Gap(10), CrossAlign(AlignStart)), func() {
			numberField("Latitude", &d.lat, latErr)
			numberField("Longitude", &d.lng, lngErr)
			numberField("Altitude (m)", &d.alt, altErr)
		})
		Container(Attrs(Gap(3)), func() {
			Label("Location name (optional)", FontSize(12), muted())
			a := DefaultTextInputAttrs()
			a.Placeholder = "e.g. Home"
			a.NoAutoFocus = true
			TextInputExt(&d.locationName, a)
		})
	})
}

func numberField(label string, buf *string, errMsg string) {
	Container(Attrs(Gap(3)), func() {
		Label(label, FontSize(12), muted())
		a := DefaultTextInputAttrs()
		a.MinWidth = 130
		a.FixedWidth = true
		a.NoAutoFocus = true
		a.Error = errMsg
		TextInputExt(buf, a)
	})
}

func clickableRow(label string) bool {
	clicked := false
	Container(Attrs(Row, Expand, FixHeight(26), CrossMid, Pad2(0, 8), Corners(4), Cursor(CursorPointer)), func() {
		if IsHovered() {
			ModAttrs(Background(210, 40, 90, 1))
		}
		if PressAction() {
			clicked = true
		}
		Label(label, FontSize(13), MaxLines(1), TextEllipsis())
	})
	return clicked
}

func trackingSection(d *prefsDraft) {
	sectionHeader(fmt.Sprintf("Tracked satellites (%d/%d)", countTrue(d.tracked), maxTrackedSats))
	Container(Attrs(Expand, Gap(8)), func() {
		Container(Attrs(Row, Expand, Gap(10), CrossMid), func() {
			Container(Attrs(Grow(1)), func() {
				a := searchInputAttrs("Filter by name or NORAD ID…")
				TextInputExt(&d.satQuery, a)
			})
			CheckBox(&d.activeOnly, "Active transponders only")
			Label(fmt.Sprintf("%d available", len(st.satOrder)), FontSize(12), muted())
		})
		Container(Attrs(FixHeight(280), Expand, Clip, Corners(6), BorderWidth(1), BorderColor(0, 0, 80, 1)), func() {
			sats := filteredSats(d.satQuery, d.activeOnly)
			if len(sats) == 0 {
				Container(Attrs(Viewport, Center), func() { Label("No satellites match the filter.") })
				return
			}
			satelliteList("prefs-sats", sats, d.tracked)
		})
	})
}

func filteredSats(query string, activeOnly bool) []*Sat {
	q := strings.ToUpper(strings.TrimSpace(query))
	var out []*Sat
	for _, sat := range st.satOrder {
		if q != "" && !strings.Contains(strings.ToUpper(sat.Name), q) && !strings.Contains(strconv.Itoa(sat.NoradID), q) {
			continue
		}
		if activeOnly && len(sat.Transponders) == 0 {
			continue
		}
		out = append(out, sat)
	}
	return out
}

func satelliteList(listKey any, sats []*Sat, tracked map[int]bool) {
	VirtualListViewExt(listKey, VirtualListAttrs{
		ItemCount:      len(sats),
		ItemKey:        func(i int) any { return sats[i] },
		ItemHeight:     func(i int, w float32) float32 { return 30 },
		KeyboardScroll: true,
		ItemView: func(i int, w float32) {
			sat := sats[i]
			Container(Attrs(Row, Expand, FixHeight(30), CrossMid, Gap(8), Pad2(0, 8)), func() {
				if IsHovered() {
					ModAttrs(Background(210, 40, 92, 1))
				}
				sel := tracked[sat.NoradID]
				CheckBox(&sel, "")
				if sel != tracked[sat.NoradID] {
					tracked[sat.NoradID] = sel
				}
				Container(Attrs(Grow(1), Clip), func() {
					Label(fmt.Sprintf("%s  (%d)", sat.Name, sat.NoradID), FontSize(13), MaxLines(1), TextEllipsis())
				})
				Filler(1)
				if n := len(sat.Transponders); n > 0 {
					Label(fmt.Sprintf("%d tp", n), FontSize(11), muted())
				}
			})
		},
	})
}

func countTrue(m map[int]bool) int {
	n := 0
	for _, v := range m {
		if v {
			n++
		}
	}
	return n
}

func elevationSection(d *prefsDraft) {
	sectionHeader("Minimum peak elevation")
	Container(Attrs(Row, Expand, Gap(12), CrossMid), func() {
		v := float32(d.minElevation)
		Slider(&v, SliderAttrs{Min: 0, Max: 90, Step: 1, Width: 260})
		d.minElevation = float64(v)
		Label(fmt.Sprintf("%.0f°", d.minElevation), FontWeight(WeightBold), FontSize(14))
		Label("Passes below this peak elevation are hidden.", FontSize(12), muted())
	})
}

func sourcesSection(d *prefsDraft) {
	sectionHeader("Orbital data sources (TLE / GP CSV / OMM JSON)")
	urlListEditor(&d.tleSources, "tle-source")
	sectionHeader("Transponder sources (CSV)")
	urlListEditor(&d.xpSources, "xp-source")
	Container(Attrs(Row, Gap(10), CrossMid), func() {
		Label(fmt.Sprintf("%d satellites loaded · last update %s", len(st.sats), lastFetchLabel()), FontSize(12), muted())
		Filler(1)
		if Button(IcoRefreshCw, "Refresh now") {
			requestRefresh()
		}
		TooltipFor(GetLastId(), "Refresh orbital and transponder data (rate-limited)")
	})
}

func lastFetchLabel() string {
	if st.lastFetch.IsZero() {
		return "never"
	}
	return st.lastFetch.Local().Format("15:04:05")
}

func urlListEditor(list *[]string, keyPrefix string) {
	del := -1
	Container(Attrs(Expand, Gap(6)), func() {
		for i := range *list {
			ContainerWithKey(fmt.Sprintf("%s-%d", keyPrefix, i), Attrs(Row, Expand, Gap(6), CrossMid), func() {
				Container(Attrs(Grow(1), Expand), func() {
					a := DefaultTextInputAttrs()
					a.NoAutoFocus = true
					a.Clearable = true
					a.MaxLength = 2048
					TextInputExt(&(*list)[i], a)
				})
				if Button(IcoTrash2, "") {
					del = i
				}
				TooltipFor(GetLastId(), "Remove source")
			})
		}
	})
	if del >= 0 && del < len(*list) {
		*list = append((*list)[:del], (*list)[del+1:]...)
	}
	if Button(IcoPlus, "Add source") {
		*list = append(*list, "")
	}
}

func appearanceSection(d *prefsDraft) {
	sectionHeader("Appearance")
	CheckBox(&d.darkMode, "Dark mode")
	CheckBox(&d.notifications, "Notify 5 minutes before a pass")
	Container(Attrs(Row, Gap(10), CrossMid), func() {
		Label("Refresh data every", FontSize(13))
		SegmentedControl(&d.refreshHours, func() {
			for _, h := range []int{2, 3, 6, 12, 24} {
				SegmentedCell(fmt.Sprintf("%dh", h), h)
			}
		})
	})
}
