package app

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/updater"
	"github.com/ntnyq/rivu/locales"
)

type updateWindow struct {
	*windowBase
}

func hasUpdateDetails(state string) bool {
	switch state {
	case "available", "installing", "installFailed", "restartRequired":
		return true
	}
	return false
}

func (a *application) openUpdateWindow() {
	if a.quitting || a.shutdownReady {
		return
	}
	if w := a.updateWindow; w != nil && !w.closed {
		w.win.Show()
		w.win.Focus()
		return
	}

	w := &updateWindow{windowBase: &windowBase{app: a}}
	w.win = mygo.NewWindow(mygo.WindowOptions{
		Title: locales.UpdatesInstall(), Width: 460, Height: 310,
		DisableResize: true, DisableMaximize: true, Content: ui.View(w.view),
	})
	a.updateWindow = w
	ctx, cancel := context.WithCancel(context.Background())
	w.win.OnClosed(func() {
		cancel()
		w.close()
		a.updateWindow = nil
	})
	previous := a.updater.Snapshot()
	go func() {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				current := a.updater.Snapshot()
				if current != previous {
					w.dispatch(func() {})
					previous = current
				}
			}
		}
	}()
}

func (w *updateWindow) view() {
	themedView(func() { w.observe(); w.render(w.app.updater.Snapshot()) })
}

func (w *updateWindow) render(s updater.Snapshot) {
	c := ui.Current()
	p := designTheme()
	c.Root().Style(style.Background(p.surface))
	busy := w.task.Running() || s.State == "installing"
	title := locales.UpdatesVersionAvailable(s.Version)
	if busy {
		title = locales.UpdatesInstalling()
	} else if s.State == "restartRequired" {
		title = locales.UpdatesRestartRequired()
	} else if s.State == "installFailed" {
		title = locales.UpdatesInstallFailed()
	} else if !hasUpdateDetails(s.State) {
		title = locales.UpdatesNothingToInstall()
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20, 22), style.Gap(13)).Children(func() {
		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.Image(appMark).Style(style.Width(35), style.Height(35))
			ui.Text(title).Style(style.FontSize(16), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
		})
		if busy && s.Total > 0 {
			progressTrack(float64(s.Downloaded)/float64(s.Total), p.blue, p.track, 6)
			ui.Text(bytes(s.Downloaded)+" / "+bytes(s.Total)).Style(style.FontSize(11), style.TextColor(p.muted))
		}
		if !busy && s.State != "restartRequired" && (s.Error != "" || w.failed || s.Notes != "") {
			ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
				if s.Error != "" {
					ui.Text(s.Error).Style(style.FontSize(11), style.TextColor(style.Palette.Danger))
				} else if w.failed {
					ui.Text(w.status).Style(style.FontSize(11), style.TextColor(style.Palette.Danger))
				} else {
					ui.Text(s.Notes).Style(style.FontSize(11), style.TextColor(p.muted))
				}
			})
		} else {
			ui.Spacer()
		}
		ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
			label := locales.CommonClose()
			if w.task.Running() {
				label = locales.CommonCancel()
			}
			actionButton("x", label, false).Style(style.FontSize(11)).OnClick(func() {
				w.win.Close()
			})
			if !busy && (s.State == "available" || s.State == "installFailed") {
				actionButton("download", locales.UpdatesDownloadAndInstall(), true).Style(style.FontSize(11)).OnClick(func() {
					w.run(locales.UpdatesInstall(), func(ctx context.Context) (string, error) {
						return locales.UpdatesInstalled(), w.app.updater.Install(ctx, false)
					}, nil)
				})
			}
			if s.State == "restartRequired" {
				actionButton("refresh", locales.UpdatesSaveAndRestart(), true).Style(style.FontSize(11)).OnClick(func() {
					w.app.requestQuit(true)
				})
			}
		})
	})
}
