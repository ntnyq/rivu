package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func TestOpenTorrentCommandDuringShutdown(t *testing.T) {
	for _, ready := range []bool{false, true} {
		for _, closedDraft := range []bool{false, true} {
			t.Run(fmt.Sprintf("shutdownReady=%t/closedDraft=%t", ready, closedDraft), func(t *testing.T) {
				a := newApplication(nil)
				a.ready = true
				a.quitting, a.shutdownReady = !ready, ready
				a.pending = []string{"queued.torrent"}
				a.post = func(func()) { t.Error("open command posted work during shutdown") }
				a.showAdd = func([]string) { t.Error("open command showed an import window during shutdown") }
				if closedDraft {
					a.add = &addWindow{windowBase: &windowBase{status: "unchanged"}}
					a.add.close()
				}
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("open command panicked during shutdown: %v", r)
					}
				}()
				a.command("open") // The menu, shortcut and command palette share this path.
				if !slices.Equal(a.pending, []string{"queued.torrent"}) {
					t.Fatal("open command changed the pending FIFO")
				}
				if a.add != nil && (a.add.job != "" || a.add.status != "unchanged" || a.add.task.Running()) {
					t.Fatal("open command started work on a closed import window")
				}
			})
		}
	}
}

func TestCommandPaletteSearchAndKeyboardDispatch(t *testing.T) {
	useTestLanguage(t, "en")
	root := t.TempDir()
	store, err := config.Open(filepath.Join(root, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := session.Open(root, lifecycleEngine{}, store.Snapshot(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if _, err := manager.Import(t.Context(), session.Import{
		Source: session.Source{Identity: session.Identity{V1: "palette"}}, Destination: t.TempDir(), Run: true,
	}); err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.app = &application{session: manager}
	w.commandPalette.Open.Set(true)
	tt := ui.NewTester(w.view, 880, 560)
	tt.Frame()
	if !tt.Focused(locales.MenuCommandPalette()) || !tt.HasText(ui.ShortcutText(ui.Cmd, ui.KeyO)) {
		t.Fatal("palette did not focus search and show a shortcut")
	}
	tt.Type("ps all")
	if !tt.HasText(locales.MenuPauseAll()) || tt.HasText(locales.MenuOpenTorrent()) {
		t.Fatal("fuzzy search did not narrow the available commands")
	}
	tt.Key(0, ui.KeyEnter)
	if w.commandPalette.Open.Get() || w.commandPalette.Query.Get() != "" {
		t.Fatal("choosing a command did not close and reset the palette")
	}
	if done := w.app.work.drained(); done != nil {
		waitSignal(t, done)
	}
	if manager.HasPendingRunIntent() || !manager.Snapshot().Tasks[0].Batch {
		t.Fatal("palette did not execute Pause All through the application")
	}
	w.commandPalette.Open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if w.commandPalette.Open.Get() {
		t.Fatal("Escape did not dismiss the palette")
	}
}
