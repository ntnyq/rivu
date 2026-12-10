package app

import (
	"github.com/egoist/mygo/ui"
	uicommand "github.com/egoist/mygo/ui/command"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) palette(c *ui.Context) {
	state := &w.commandPalette
	var items []uicommand.Item
	if state.Open {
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
	}
	if id, chosen := uicommand.Palette(c, state, items); chosen {
		w.app.command(id)
	}
}
