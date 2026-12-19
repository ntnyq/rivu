package app

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) confirmations() {
	w.relocationConfirmation()
	ui.Dialog(w.removeOpen, func(p ui.Element) {
		trashFiles := ui.NewSignal(false)
		p.Style(s.Width(450), s.Padding(24), s.Gap(16)).Children(func() {
			ui.Text(locales.RemovalTitle(len(w.removeIDs))).Style(s.FontSize(20), s.FontWeight(s.Bold))
			trash := locales.FilesTrashName(runtime.GOOS)
			ui.Text(locales.RemovalHint(trash))
			ui.Checkbox(trashFiles, locales.RemovalTrashFiles(trash))
			ui.Row().Style(s.Gap(10)).Children(func() {
				actionButton("x", locales.CommonCancel(), false).OnClick(func() {
					w.removeOpen.Set(false)
				})
				actionButton("trash", locales.CommonRemove(), true).OnClick(func() {
					w.app.execute(session.Command{Kind: session.CommandRemove, IDs: w.removeIDs, Trash: trashFiles.Get()})
					w.removeOpen.Set(false)
				})
			})
		})
	})
	ui.Dialog(w.quitConfirm, func(p ui.Element) {
		rememberQuit := ui.NewSignal(false)
		p.Style(s.Width(430), s.Padding(24), s.Gap(16)).Children(func() {
			title, confirm := locales.QuitTitle(), locales.QuitSaveAndQuit()
			if w.quitRestart {
				title = locales.UpdatesRestartRequired()
				confirm = locales.UpdatesSaveAndRestart()
			}
			ui.Text(title).Style(s.FontSize(20), s.FontWeight(s.Bold))
			ui.Text(locales.QuitHint())
			ui.Checkbox(rememberQuit, locales.QuitDontAsk())
			ui.Row().Style(s.Gap(10)).Children(func() {
				actionButton("play", locales.QuitKeepDownloading(), false).OnClick(func() {
					w.quitConfirm.Set(false)
				})
				actionButton("check", confirm, true).OnClick(func() {
					w.quitConfirm.Set(false)
					w.app.shutdown(w.quitRestart, rememberQuit.Get())
				})
			})
		})
	})
}
