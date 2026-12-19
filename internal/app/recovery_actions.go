package app

import (
	"context"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/problem"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func problemText(issue *problem.Error, fallback string) string {
	if issue == nil {
		return fallback
	}
	labels := map[problem.Code]string{
		problem.DiskFull:        locales.RecoveryDiskFull(),
		problem.Destination:     locales.RecoveryDestination(),
		problem.Metadata:        locales.RecoveryMetadata(),
		problem.Persistence:     locales.RecoveryPersistence(),
		problem.RestoreDisabled: locales.RecoveryRestoreDisabled(),
		problem.Conflict:        locales.FilesDestinationConflict(),
		problem.Engine:          locales.RecoveryEngine(),
	}
	text := labels[issue.Code]
	if issue.Message != nil {
		return text + "\n" + issue.Message(locales.In(i18n.Locale()))
	}
	if issue.Context != "" {
		text += "\n" + issue.Context
	}
	if issue.Cause != nil {
		text += "\n" + issue.Cause.Error()
	}
	return text
}
func taskError(task session.Task) string { return problemText(task.Issue, task.Error) }

func (w *mainWindow) chooseRelocation(id string) {
	var destination string
	w.run(locales.FilesChooseDownloadFolder(), func(context.Context) (string, error) {
		var err error
		destination, err = w.desktop.PickFolder()
		return locales.FilesFolderSelected(), err
	}, func() {
		w.relocateID, w.relocatePath = id, destination
		w.relocateOpen.Set(true)
	})
}
func (w *mainWindow) relocationConfirmation() {
	ui.Dialog(w.relocateOpen, func(panel ui.Element) {
		panel.Style(s.Width(460), s.Padding(24), s.Gap(12)).Children(func() {
			ui.Text(locales.RelocationConfirm()).Style(s.FontWeight(s.Bold))
			ui.Text(w.relocatePath).Style(s.MaxLines(3))
			ui.Text(locales.RelocationHint())
			ui.Button(locales.CommonCancel()).OnClick(func() {
				w.relocateOpen.Set(false)
			})
			ui.Button(locales.RelocationConfirm()).OnClick(func() {
				w.app.execute(session.Command{Kind: session.CommandRelocate, IDs: []string{w.relocateID}, Destination: w.relocatePath})
				w.relocateOpen.Set(false)
			})
		})
	})
}
