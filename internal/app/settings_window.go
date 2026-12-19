package app

import (
	"context"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/locales"
)

type settingsWindow struct {
	*windowBase
	store                                                *config.Store
	settings                                             config.Settings
	settingsTab                                          int
	loginStatus                                          string
	destination, concurrent, seedRatio, listenPort       string
	downloadLimit, uploadLimit, slowDownload, slowUpload bandwidthInput
	seedMode                                             int
	seedHours, scheduleStart, scheduleEnd                string
}

func loginStatus() string {
	return locales.SettingsLoginStatus(strconv.FormatBool(mygo.App.OpenAtLogin()))
}

func newSettingsWindow(store *config.Store) *settingsWindow {
	w := &settingsWindow{windowBase: &windowBase{}, store: store, settings: store.Snapshot()}
	w.resetSettings()
	return w
}
func (a *application) openSettings() {
	if a.quitting || a.shutdownReady {
		return
	}
	if a.settingsWindow != nil && !a.settingsWindow.closed {
		a.settingsWindow.win.Show()
		a.settingsWindow.win.Focus()
		return
	}
	if a.settingsSaving {
		a.reopenSettings = true
		return
	}
	w := newSettingsWindow(a.store)
	w.app = a
	w.loginStatus = loginStatus()
	opts := settingsWindowOptions(runtime.GOOS)
	opts.Content = ui.View(w.settingsView)
	w.win = mygo.NewWindow(opts)
	w.desktop.Parent = w.win
	w.win.OnClosed(w.close)
	a.settingsWindow = w
}
func (w *settingsWindow) pickFolder() {
	var folder string
	w.run(locales.FilesChooseDownloadFolder(), func(context.Context) (string, error) {
		var err error
		folder, err = w.desktop.PickFolder()
		return locales.FilesFolderSelected(), err
	}, func() { w.destination = filepath.Clean(folder) })
}
