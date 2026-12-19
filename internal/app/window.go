package app

import (
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	uicommand "github.com/egoist/mygo/ui/command"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/files"
	"github.com/ntnyq/rivu/internal/session"
)

type mainWindow struct {
	*windowBase
	store                                 *config.Store
	settings                              config.Settings
	snapshot                              session.Snapshot
	diskFree, diskTotal                   int64
	sidebarHidden, inspector              bool
	listState                             *ui.ListElement[taskListItem, string]
	selected                              *ui.Set[string]
	filter, sort, tab                     int
	search                                *ui.Signal[string]
	tagsDraft                             tagDraft
	inspectorWidth                        *ui.Signal[float32]
	tagFilter, tagsTask                   string
	commandPalette                        *uicommand.State
	fileTask                              string
	fileState                             fileTreeState
	relocateID, relocatePath              string
	relocateOpen, removeOpen, quitConfirm *ui.Signal[bool]
	quitRestart                           bool
	removeIDs                             []string
}

func newWindow(store *config.Store) *mainWindow {
	return &mainWindow{
		windowBase:     &windowBase{},
		commandPalette: uicommand.NewState(),
		search:         ui.NewSignal(""),
		inspectorWidth: ui.NewSignal(defaultInspectorWidth),
		relocateOpen:   ui.NewSignal(false),
		removeOpen:     ui.NewSignal(false),
		quitConfirm:    ui.NewSignal(false),
		store:          store,
		settings:       store.Snapshot(),
		selected:       ui.NewSet[string](),
	}
}
func (a *application) openWindow() *mainWindow {
	if a.window != nil && !a.window.closed {
		if a.window.win.IsMinimized() {
			a.window.win.Restore()
		}
		a.window.win.Show()
		a.window.win.Focus()
		return a.window
	}
	w := newWindow(a.store)
	w.app = a
	w.snapshot = a.snapshot
	opts := mainWindowOptions(runtime.GOOS)
	opts.Content = ui.View(w.view)
	w.win = mygo.NewWindow(opts)
	w.desktop.Parent = w.win
	w.win.OnClosed(w.close)
	a.window = w
	w.refreshDisk()
	return w
}
func (w *mainWindow) refreshDisk() {
	destination := w.settings.Destination
	go func() {
		free, total, err := files.DiskSpace(destination)
		if err != nil {
			free, total, err = files.DiskSpace(filepath.Dir(destination))
		}
		if err == nil {
			w.dispatch(func() {
				if w.settings.Destination == destination {
					w.diskFree, w.diskTotal = free, total
				}
			})
		}
	}()
}
