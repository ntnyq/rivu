package app

import (
	"github.com/egoist/mygo/ui"
	uicommand "github.com/egoist/mygo/ui/command"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) palette() {
	state := w.commandPalette
	var items []uicommand.Item

	state.Label = locales.MenuCommandPalette()
	state.Placeholder = locales.PaletteSearchPlaceholder()
	state.EmptyText = locales.PaletteNoMatches()
	if w.app != nil {
		for _, cmd := range w.app.commands() {
			items = append(items, uicommand.Item{
				ID: cmd.id, Title: cmd.label,
				Shortcut: uicommand.Shortcut{Mods: ui.Cmd, Key: cmd.key},
			})
		}
	}
	uicommand.Palette(state, items, func(id string) { w.app.command(id) })
}
