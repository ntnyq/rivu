package app

import (
	"context"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/updater"
	"github.com/ntnyq/rivu/locales"
)

func (w *settingsWindow) updateSettingsView(p palette) {
	if !w.settings.AutoCheck {
		w.settings.AutoInstall = false
	}
	ui.Row().Style(style.Gap(13)).Children(func() {
		ui.Image(appMark).Style(style.Width(48), style.Height(48))
		ui.Column().Style(style.Gap(7)).Children(func() {
			ui.Text("Rivu").Style(style.FontSize(16), style.FontWeight(style.Bold))
			ui.Text(locales.AboutVersion(version)).Style(style.FontSize(11), style.TextColor(p.muted))
		})
	})
	s := updater.Snapshot{State: "idle"}
	available := w.app != nil && w.app.updater != nil
	if available {
		s = w.app.updater.Snapshot()
	}
	labels := map[string]string{"idle": locales.UpdatesNotChecked(), "checking": locales.UpdatesChecking(), "unavailable": locales.UpdatesUnavailable(), "upToDate": locales.UpdatesUpToDate(), "available": locales.UpdatesVersionAvailable(s.Version), "installing": locales.UpdatesInstalling(), "restartRequired": locales.UpdatesRestartRequired(), "failed": locales.UpdatesCheckFailed(), "installFailed": locales.UpdatesInstallFailed()}
	settingGroup(func() {
		ui.Column().Style(style.Padding(17, 0), style.Gap(11)).Children(func() {
			ui.Text(labels[s.State]).Style(style.FontSize(12), style.FontWeight(style.Bold))
			if s.Error != "" && s.State != "installFailed" {
				ui.Text(s.Error).Style(style.FontSize(11), style.TextColor(p.muted))
			}
			if s.State == "idle" {
				ui.Text(locales.UpdatesCheckHint()).Style(style.FontSize(11), style.TextColor(p.muted))
			}
			if !s.LastSuccess.IsZero() {
				ui.Text(locales.UpdatesLastChecked(s.LastSuccess.Format("2006-01-02 15:04"))).Style(style.FontSize(10), style.TextColor(p.muted))
			}
			if hasUpdateDetails(s.State) {
				actionButton("download", locales.UpdatesView(), true).Style(style.FontSize(11)).Disabled(w.task.Running()).OnClick(func() {
					w.app.openUpdateWindow()
				})
			}
		})
	})
	settingGroup(func() {
		w.switchRow(locales.UpdatesAutoCheck(), locales.UpdatesAutoCheckHint(), &w.settings.AutoCheck, false, true)
		w.switchRow(locales.UpdatesAutoInstall(), locales.UpdatesAutoInstallHint(), &w.settings.AutoInstall, true, w.settings.AutoCheck)
	})

	ui.Row().Style(style.Gap(8), style.Wrap(true), style.Justify(style.SpaceBetween)).Children(func() {
		actionButton("refresh", locales.UpdatesCheck(), false).Style(style.FontSize(11)).Disabled(!available || w.task.Running() || s.State == "installing" || s.State == "restartRequired").OnClick(func() {
			w.run(locales.UpdatesCheck(), func(ctx context.Context) (string, error) {
				return locales.UpdatesCheckComplete(), w.app.updater.Check(ctx)
			}, func() {
				if hasUpdateDetails(w.app.updater.Snapshot().State) {
					w.app.openUpdateWindow()
				}
			})
		})
		ui.Row().Style(style.Gap(8), style.NoShrink(true)).Children(func() {
			actionButton("feedback", locales.CommonFeedback(), false).Style(style.FontSize(11)).OnClick(func() {
				w.openURL(repository + "/issues/new/choose")
			})
			actionButton("globe", locales.CommonWebsite(), false).Style(style.FontSize(11)).OnClick(func() {
				w.openURL(website)
			})
			actionButton("github", "GitHub", false).Style(style.FontSize(11)).OnClick(func() {
				w.openURL(repository)
			})
		})
	})
	ui.Text(locales.UpdatesInstallHint()).Style(style.FontSize(11), style.TextColor(p.muted))
}
