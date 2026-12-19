package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Each form edits its own draft. Keep the draft in sync while the control
// is mounted so changing tabs or submitting reads the latest value.
func draftSignal[T comparable](value *T) *ui.Signal[T] {
	signal := ui.NewSignal(*value)
	ui.Watch(signal.Get, func(v, _ T) { *value = v })
	return signal
}

func glyph(name string, size float32, color s.Color) {
	ui.Icon(symbol(name)).Style(s.Width(size), s.Height(size), s.TextColor(color))
}
func iconButton(name, label string) ui.Element {
	e := ui.ButtonBase().Key(label).Style(s.Width(29), s.Height(29), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).Label(label).Tooltip(label)
	e.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	e.Children(func() { glyph(name, 17, s.Palette.TextMuted) })
	return e
}

// actionButton keeps the native button behavior and theme for icon/text actions.
func actionButton(name, label string, primary bool) ui.Element {
	var button ui.Element
	if primary {
		button = ui.PrimaryButton("")
	} else {
		button = ui.Button("")
	}
	return button.Label(label).Children(func() {
		ui.Icon(symbol(name)).Style(s.Width(14), s.Height(14), s.NoShrink(true))
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// menuControl centers the disclosure icon independently of the text baseline.
func menuControl(label, value string) ui.Element {
	return ui.Button("").Key(label).Label(label).Style(s.Height(28), s.MinWidth(112), s.Padding(0, 10), s.Gap(10)).Children(func() {
		ui.Text(value).Style(s.FontSize(11), s.SingleLine(true), s.Grow(1))
		ui.Icon(symbol("chevron-down")).Style(s.Width(12), s.Height(12), s.NoShrink(true))
	})
}

func navigationButton(label string, selected bool, p palette) ui.Element {
	button := ui.ButtonBase().Key(label).Label(label).Style(s.Height(36), s.Width(s.Fill), s.Padding(0, 10), s.Gap(9), s.Radius(6), s.Justify(s.Start))
	if selected {
		button.Style(s.Background(p.blue), s.TextColor(s.Hex("#ffffff")))
	} else {
		button.Style(s.Hover(s.Background(p.track)), s.Pressed(s.Background(p.soft)))
	}
	return button
}

// Compact controls use row and footer sizes, without inheriting
// the larger toolbar hit box that shifts task text and progress tracks.
func compactIconButton(name, label string, size, iconSize float32, color s.Color) ui.Element {
	e := ui.ButtonBase().Key(label).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(5), s.Justify(s.Center)).Label(label).Tooltip(label)
	e.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	e.Children(func() { glyph(name, iconSize, color) })
	return e
}
