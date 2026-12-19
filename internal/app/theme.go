package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
)

type palette struct{ surface, sidebar, alt, text, muted, line, blue, soft, green, orange, track s.Color }

func paletteFor(dark bool) palette {
	p := palette{s.Hex("#ffffff"), s.Hex("#f0f1f5"), s.Hex("#f7f8fa"), s.Hex("#20232a"), s.Hex("#626975"), s.Hex("#e3e5e9"), s.Hex("#0868db"), s.Hex("#eaf2ff"), s.Hex("#25834c"), s.Hex("#a75a0a"), s.Hex("#e5e8ed")}
	if dark {
		p = palette{s.Hex("#202226"), s.Hex("#27292e"), s.Hex("#272a30"), s.Hex("#f1f2f5"), s.Hex("#a8aeb9"), s.Hex("#3b3e45"), s.Hex("#5aa2ff"), s.Hex("#283d59"), s.Hex("#6bc18b"), s.Hex("#e9af67"), s.Hex("#40444d")}
	}
	return p
}
func appTheme(theme *ui.Theme) *ui.Theme {
	p := paletteFor(theme.Dark)
	theme.Background = p.surface
	theme.Surface = p.surface
	theme.SurfaceHover = p.track
	theme.SurfacePressed = p.soft
	theme.Text = p.text
	theme.TextMuted = p.muted
	theme.Border = p.line
	theme.Accent = p.blue
	theme.Success = p.green
	theme.Warning = p.orange
	theme.FontSize = 12
	theme.Radius = 6
	return theme
}
func designTheme() palette { return paletteFor(ui.Current().Theme().Dark) }
func themedView(body func()) {
	c := ui.Current()
	c.SetThemes(appTheme(ui.LightTheme()), appTheme(ui.DarkTheme()))
	ui.Dynamic(func() { c.Locale(); c.Theme(); body() })
}
func taskColor(phase session.Phase) s.Color {
	switch phase {
	case "completed", "seeding":
		return s.Palette.Success
	case "error":
		return s.Palette.Warning
	case "paused":
		return s.Hex("#9ca7b9")
	}
	return s.Palette.Accent
}
func progressTrack(value float64, color, track s.Color, height float32) {
	boundProgress(func() float64 { return value }, color, track, height)
}
func boundProgress(value func() float64, color, track s.Color, height float32) {
	ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Radius(height), s.Background(track)).Children(func() {
		ui.Box().Style(s.Width(func() s.Length { return s.Percent(float32(min(1, max(0, value())) * 100)) }), s.Height(height), s.Radius(height), s.Background(color))
	})
}
