package main

import (
	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// Palette inspired by the historical SatSat iOS app: a dark navy chrome, a
// vivid red accent, white content, and blue live markers.
var (
	satsatNavy     = Vec4{223, 49, 27, 1} // #223668
	satsatNavyDeep = Vec4{223, 52, 19, 1}
	satsatRed      = Vec4{356, 82, 52, 1} // #e91e2b-ish
	satsatRedSoft  = Vec4{356, 70, 90, 1}
)

// setupTheme installs the SatSat-inspired light and dark schemes. Call once
// before the first frame, and before SetDarkMode in RootView.
func setupTheme() {
	SetLightColorScheme(satsatLightScheme())
	SetDarkColorScheme(satsatDarkScheme())
}

// muted returns the secondary text style for the active theme.
func muted() TextStyleFn {
	return MutedText
}

// warnText returns the alert text style for the active theme.
func warnText() TextStyleFn {
	return ToneText(ToneDanger)
}

func applySatSatSemantics(s *ColorScheme, dark bool) {
	s.Divider = s.Surfaces.Canvas.Border
	s.Surfaces.Sidebar = SurfaceColors{Background: s.Surfaces.Canvas.Background, Text: s.Surfaces.Canvas.Text, Border: s.Divider}
	s.Surfaces.Subtle = SurfaceColors{Background: s.Surfaces.Panel.Border, Text: s.Surfaces.Panel.Text, Border: s.Divider}
	s.Surfaces.Elevated = s.Surfaces.Panel
	s.Scrim = Vec4{0, 0, 0, 0.45}
	s.Overlay = SurfaceColors{Background: Vec4{223, 45, 18, 0.96}, Text: Vec4{0, 0, 100, 1}, Border: Vec4{223, 40, 30, 1}}
	s.Table.ResizeHandle = satsatRed
	if dark {
		s.Progress.Fill = Vec4{356, 74, 52, 1}
		s.Progress.Track = Vec4{220, 12, 26, 1}
		s.TextInput.ErrorBorder = Vec4{356, 80, 60, 1}
		s.TextInput.ErrorText = Vec4{356, 85, 68, 1}
		s.Tones.Accent = ToneColors{Solid: Vec4{356, 74, 50, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{356, 55, 20, 1}, SoftBorder: Vec4{356, 60, 38, 1}, Text: Vec4{356, 85, 72, 1}}
		s.Tones.Success = ToneColors{Solid: Vec4{120, 60, 38, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{120, 40, 22, 1}, SoftBorder: Vec4{120, 45, 34, 1}, Text: Vec4{120, 60, 66, 1}}
		s.Tones.Warning = ToneColors{Solid: Vec4{36, 86, 52, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{36, 50, 24, 1}, SoftBorder: Vec4{36, 55, 38, 1}, Text: Vec4{40, 85, 70, 1}}
		s.Tones.Danger = ToneColors{Solid: Vec4{356, 74, 50, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{356, 45, 22, 1}, SoftBorder: Vec4{356, 55, 40, 1}, Text: Vec4{356, 85, 72, 1}}
		s.Tones.Neutral = ToneColors{Solid: Vec4{220, 16, 35, 1}, OnSolid: Vec4{220, 12, 90, 1}, SoftBg: Vec4{0, 0, 22, 1}, SoftBorder: Vec4{220, 14, 32, 1}, Text: Vec4{220, 12, 78, 1}}
		s.List.Selected = SurfaceColors{Background: s.Tones.Accent.SoftBg, Text: s.Tones.Accent.Text, Border: s.Tones.Accent.SoftBorder}
		s.List.Hovered = SurfaceColors{Background: s.Table.Hovered, Text: s.Surfaces.Panel.Text}
	} else {
		s.Tones.Accent = ToneColors{Solid: satsatRed, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{356, 82, 94, 1}, SoftBorder: Vec4{356, 82, 82, 1}, Text: Vec4{356, 80, 40, 1}}
		s.Tones.Success = ToneColors{Solid: Vec4{120, 60, 35, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{120, 60, 88, 1}, SoftBorder: Vec4{120, 45, 72, 1}, Text: Vec4{120, 50, 25, 1}}
		s.Tones.Warning = ToneColors{Solid: Vec4{36, 90, 46, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{36, 90, 92, 1}, SoftBorder: Vec4{36, 75, 76, 1}, Text: Vec4{30, 80, 30, 1}}
		s.Tones.Danger = ToneColors{Solid: Vec4{356, 75, 44, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{356, 80, 94, 1}, SoftBorder: Vec4{356, 80, 82, 1}, Text: Vec4{356, 80, 40, 1}}
		s.Tones.Neutral = ToneColors{Solid: Vec4{220, 12, 35, 1}, OnSolid: Vec4{0, 0, 100, 1}, SoftBg: Vec4{0, 0, 93, 1}, SoftBorder: Vec4{220, 12, 82, 1}, Text: Vec4{220, 14, 28, 1}}
		s.List.Selected = SurfaceColors{Background: s.Tones.Accent.SoftBg, Text: s.Tones.Accent.Text, Border: s.Tones.Accent.SoftBorder}
		s.List.Hovered = SurfaceColors{Background: s.Table.Hovered, Text: s.Surfaces.Panel.Text}
	}
}

func satsatLightScheme() ColorScheme {
	s := LightColorScheme()
	s.Surfaces.Canvas = SurfaceColors{Background: Vec4{220, 12, 97, 1}, Text: Vec4{220, 14, 15, 1}, Border: Vec4{220, 12, 82, 1}}
	s.Surfaces.Panel = SurfaceColors{Background: Vec4{0, 0, 100, 1}, Text: Vec4{0, 0, 12, 1}, Border: Vec4{220, 12, 87, 1}}
	s.Surfaces.Toolbar = SurfaceColors{Background: satsatNavy, Text: Vec4{0, 0, 100, 1}, Border: satsatNavyDeep}
	s.MutedText = Vec4{220, 14, 42, 1}
	s.SubtleText = Vec4{220, 12, 55, 1}
	s.Buttons.Primary = ButtonStyleWithAccent(s.Buttons.Primary, satsatRed)
	s.Buttons.Destructive = ButtonStyleWithAccent(s.Buttons.Destructive, Vec4{356, 75, 44, 1})
	s.FocusRing = satsatRed
	s.CheckBox = SelectionStyleWithAccent(s.CheckBox, satsatRed)
	s.Segmented = SelectionStyleWithAccent(s.Segmented, satsatRed)
	s.Slider.Track = satsatRed
	s.Table.Header = SurfaceColors{Background: Vec4{223, 22, 92, 1}, Text: satsatNavy, Border: Vec4{223, 18, 84, 1}}
	s.Table.Body = SurfaceColors{Background: Vec4{0, 0, 100, 1}, Text: Vec4{0, 0, 12, 1}, Border: Vec4{220, 12, 88, 1}}
	s.Table.Hovered = Vec4{223, 40, 95, 1}
	s.Table.Sorted = Vec4{223, 35, 92, 1}
	s.Table.Selected = SurfaceColors{Background: Vec4{356, 82, 93, 1}, Text: Vec4{0, 0, 12, 1}, Border: satsatRed}
	s.ScrollBar = ScrollBarStyle{
		Track:   Vec4{0, 0, 0, 0},
		Normal:  Vec4{223, 20, 70, 0.6},
		Hovered: Vec4{223, 25, 55, 0.8},
		Pressed: Vec4{223, 30, 45, 0.9},
	}
	applySatSatSemantics(&s, false)
	return s
}

func satsatDarkScheme() ColorScheme {
	s := DarkColorScheme()
	s.Surfaces.Canvas = SurfaceColors{Background: Vec4{220, 18, 12, 1}, Text: Vec4{220, 12, 90, 1}, Border: Vec4{220, 14, 22, 1}}
	s.Surfaces.Panel = SurfaceColors{Background: Vec4{220, 16, 17, 1}, Text: Vec4{220, 12, 90, 1}, Border: Vec4{220, 14, 26, 1}}
	s.Surfaces.Toolbar = SurfaceColors{Background: satsatNavyDeep, Text: Vec4{0, 0, 100, 1}, Border: Vec4{223, 54, 12, 1}}
	s.MutedText = Vec4{220, 12, 68, 1}
	s.SubtleText = Vec4{220, 12, 55, 1}
	s.Buttons.Primary = ButtonStyleWithAccent(s.Buttons.Primary, Vec4{356, 74, 50, 1})
	s.FocusRing = Vec4{356, 80, 62, 1}
	s.CheckBox = SelectionStyleWithAccent(s.CheckBox, Vec4{356, 74, 50, 1})
	s.Segmented = SelectionStyleWithAccent(s.Segmented, Vec4{356, 74, 50, 1})
	s.Slider.Track = Vec4{356, 74, 52, 1}
	s.Table.Header = SurfaceColors{Background: Vec4{223, 30, 18, 1}, Text: Vec4{0, 0, 92, 1}, Border: Vec4{223, 25, 26, 1}}
	s.Table.Hovered = Vec4{223, 30, 22, 1}
	s.Table.Sorted = Vec4{223, 32, 26, 1}
	s.Table.Selected = SurfaceColors{Background: Vec4{356, 55, 22, 1}, Text: Vec4{220, 12, 90, 1}, Border: Vec4{356, 74, 50, 1}}
	applySatSatSemantics(&s, true)
	return s
}
