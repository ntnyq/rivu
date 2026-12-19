package app

import (
	"fmt"
	"runtime"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

func (w *settingsWindow) resetSettings() {
	s := w.settings
	w.destination = s.Destination
	w.concurrent = strconv.Itoa(s.Concurrent)
	w.seedRatio = strconv.FormatFloat(s.SeedRatio, 'f', -1, 64)
	if s.SeedRatio <= 0 {
		w.seedRatio = "2"
	}
	w.downloadLimit = bandwidthValue(s.DownloadLimit)
	w.uploadLimit = bandwidthValue(s.UploadLimit)
	w.slowDownload = bandwidthValue(s.SlowDownload)
	w.slowUpload = bandwidthValue(s.SlowUpload)
	w.listenPort = strconv.Itoa(s.ListenPort)
	w.seedMode = 1
	if s.SeedRatio == 0 {
		w.seedMode = 0
	}
	if s.SeedRatio < 0 {
		w.seedMode = 2
	}
	w.seedHours = strconv.FormatFloat(float64(s.SeedLimitSeconds)/3600, 'f', -1, 64)
	w.scheduleStart = fmt.Sprintf("%02d:%02d", s.ScheduleStart/60, s.ScheduleStart%60)
	w.scheduleEnd = fmt.Sprintf("%02d:%02d", s.ScheduleEnd/60, s.ScheduleEnd%60)
}
func field(label string, v *string) {
	ui.Column().Style(style.Gap(5)).Children(func() { ui.Text(label).Style(style.FontSize(12)); ui.TextInput(draftSignal(v)).Label(label) })
}
func settingGroup(body func()) {
	ui.Column().Style(style.Padding(0, 14), style.Radius(9), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface)).Children(body)
}
func (w *settingsWindow) switchRow(title, caption string, value *bool, line bool, enabled bool) {
	row := ui.Row().Key(title).Style(style.Padding(15, 0), style.Gap(20))
	if line {
		row.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border))
	}
	row.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(5)).Children(func() {
			ui.Text(title).Style(style.FontSize(12))
			if caption != "" {
				ui.Text(caption).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
			}
		})
		signal := ui.NewSignal(*value)
		ui.Watch(signal.Get, func(v, _ bool) {
			if *value != v {
				*value = v
				w.refresh()
			}
		})
		ui.Switch(signal, "").Label(title).Disabled(!enabled).Style(style.Width(29), style.Height(17))
	})
}
func (w *settingsWindow) settingsView() { w.settingsViewFor(runtime.GOOS) }
func (w *settingsWindow) settingsViewFor(goos string) {
	themedView(func() { w.observe(); w.renderSettings(goos) })
}
func (w *settingsWindow) renderSettings(goos string) {
	c := ui.Current()
	p := designTheme()
	c.Root().Style(style.Background(p.alt))
	labels := []string{locales.SettingsGeneral(), locales.SettingsDownloads(), locales.CommonConnections(), locales.SettingsNotifications(), locales.SettingsUpdates(), locales.SettingsAutomation()}
	icons := []string{"settings", "download", "globe", "bell", "refresh", "settings"}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Row().Style(style.Height(50), style.NoShrink(true), style.Justify(style.Center), style.Background(p.sidebar), style.BorderColor(p.line), style.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() { ui.Text(locales.SettingsLabel()).Style(style.FontSize(13), style.FontWeight(style.Bold)) })
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Width(168), style.NoShrink(true), style.Padding(18, 10), style.Gap(3), style.Background(p.sidebar), style.BorderColor(p.line), style.BorderWidth(0, 1, 0, 0)).Children(func() {
				for i, label := range labels {
					selected := i == w.settingsTab
					ink, ic := p.text, p.blue
					row := navigationButton(label, selected, p).Style(style.Height(37))
					if selected {
						ink = style.Hex("#ffffff")
						ic = ink
					}
					row.Children(func() {
						glyph(icons[i], 17, ic)
						ui.Text(label).Style(style.FontSize(12), style.TextColor(ink))
					})
					row.OnClick(func() {
						w.settingsTab = i
						w.refresh()
					})
				}
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(27, 29, 16, 29), style.Gap(20)).Children(func() {
				ui.Text(labels[w.settingsTab]).Style(style.FontSize(19), style.FontWeight(style.Bold))
				ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
					ui.Column().Style(style.Gap(17)).Children(func() {
						switch w.settingsTab {
						case 0:
							settingGroup(func() {
								ui.Row().Style(style.Padding(15, 0)).Children(func() {
									ui.Text(locales.SettingsAppearance()).Style(style.FontSize(12))
									ui.Spacer()
									labels := map[string]string{"system": locales.CommonFollowSystem(), "light": locales.SettingsThemeLight(), "dark": locales.SettingsThemeDark()}
									menuControl(locales.SettingsAppearance(), labels[w.settings.Theme]).Style(style.Width(145)).Menu(func(m *ui.Menu) {
										for _, v := range []string{"system", "light", "dark"} {
											m.Item(labels[v]).Checked(w.settings.Theme == v).OnClick(func() {
												w.settings.Theme = v
												w.refresh()
											})
										}
									})
								})
								ui.Row().Style(style.Padding(15, 0), style.BorderColor(p.line), style.BorderWidth(1, 0, 0, 0)).Children(func() {
									ui.Text(locales.SettingsLanguage()).Style(style.FontSize(12))
									ui.Spacer()
									menuControl(locales.SettingsLanguageLabel(), languageName(w.settings.Language)).Style(style.Width(145)).Menu(func(m *ui.Menu) {
										for _, code := range append([]string{"system"}, locales.Catalog.Languages()...) {
											m.Item(languageName(code)).Checked(w.settings.Language == code).OnClick(func() {
												w.settings.Language = code
												w.refresh()
											})
										}
									})
								})
								w.switchRow(locales.SettingsTray(goos), locales.SettingsTrayHint(goos), &w.settings.Tray, true, true)
							})
							settingGroup(func() {
								w.switchRow(locales.SettingsLoginEnable(), "", &w.settings.Login, false, true)
								w.switchRow(locales.SettingsLoginBackground(), locales.SettingsLoginBackgroundHint(goos), &w.settings.BackgroundLogin, true, w.settings.Login && canRunInBackground(goos, w.settings.Tray))
								w.switchRow(locales.SettingsRestore(), locales.SettingsRestoreHint(), &w.settings.Restore, true, true)
							})
							settingGroup(func() {
								w.switchRow(locales.SettingsConfirmQuit(), locales.SettingsConfirmQuitHint(), &w.settings.ConfirmQuit, false, true)
							})
							ui.Text(locales.SettingsLanguageHint()).Style(style.FontSize(11), style.TextColor(p.muted))
							ui.Text(locales.SettingsBackgroundHint(goos)).Style(style.FontSize(11), style.TextColor(p.muted))
							if w.loginStatus != "" {
								ui.Text(w.loginStatus+" · "+locales.SettingsStartupHint(goos)).Style(style.FontSize(10), style.TextColor(p.muted))
							}

						case 1:
							settingGroup(func() {
								ui.Column().Style(style.Padding(15, 0), style.Gap(10)).Children(func() {
									ui.Text(locales.SettingsDestination()).Style(style.FontSize(12))
									ui.Row().Style(style.Gap(8)).Children(func() {
										ui.TextInput(draftSignal(&w.destination)).Label(locales.SettingsDestinationLabel()).Style(style.FontSize(11), style.Grow(1), style.MinWidth(0))
										actionButton("folder", locales.CommonChoose(), false).Style(style.FontSize(11)).OnClick(func() {
											w.pickFolder()
										})
									})
								})
								settingField(locales.SettingsConcurrency(), &w.concurrent, true)
								w.seedingControl(&w.seedMode)
								if w.seedMode == 1 {
									label := locales.SettingsSeedRatio()
									settingControl(label, true, func() {
										ui.DecimalInput(draftSignal(&w.seedRatio), "0.01", "", "0.10").Label(label)
									})
								}
								settingField(locales.SettingsSeedHours(), &w.seedHours, true)
							})
							settingGroup(func() {
								w.bandwidthField(locales.SettingsDownloadLimit(), &w.downloadLimit, false)
								w.bandwidthField(locales.SettingsUploadLimit(), &w.uploadLimit, true)
								w.bandwidthField(locales.SettingsTemporaryDownloadLimit(), &w.slowDownload, true)
								w.bandwidthField(locales.SettingsTemporaryUploadLimit(), &w.slowUpload, true)
							})
							ui.Text(locales.SettingsBandwidthHint()).Style(style.FontSize(10), style.TextColor(p.muted))

						case 2:
							settingGroup(func() {
								ui.Column().Style(style.Padding(15, 0), style.Gap(10)).Children(func() { field(locales.SettingsListenPort(), &w.listenPort) })
								w.switchRow(locales.SettingsDht(), locales.SettingsPublicOnly(), &w.settings.DHT, true, true)
								w.switchRow(locales.SettingsPex(), locales.SettingsPublicOnly(), &w.settings.PEX, true, true)
								w.switchRow(locales.SettingsPeerProxyFallback(), locales.SettingsPeerProxyFallbackHint(), &w.settings.PeerProxyFallback, true, true)
							})
							ui.Text(locales.SettingsConnectionsHint()).Style(style.FontSize(11), style.TextColor(p.muted))
						case 3:
							settingGroup(func() {
								w.switchRow(locales.SettingsNotifyComplete(), locales.SettingsNotifyCompleteHint(), &w.settings.NotifyComplete, false, true)
								w.switchRow(locales.SettingsNotifyError(), locales.SettingsNotifyErrorHint(), &w.settings.NotifyError, true, true)
							})
							ui.Text(locales.SettingsNotificationsHint(goos)).Style(style.FontSize(11), style.TextColor(p.muted))

						case 4:
							w.updateSettingsView(p)
						case 5:
							w.automationView()

						}
					})
				})
				ui.Row().Style(style.Gap(12)).Children(func() {
					ui.Text(w.status).Style(style.FontSize(10), style.TextColor(p.muted), style.Grow(1), style.MinWidth(0), style.MaxLines(2))
					actionButton("check", locales.SettingsSave(), true).Style(style.FontSize(12)).Disabled(w.task.Running()).OnClick(func() {
						w.saveSettings()
					})
				})
			})
		})
	})
}
func settingField(label string, value *string, line bool) {
	settingControl(label, line, func() {
		ui.TextInput(draftSignal(value)).Label(label).Style(style.Width(145), style.FontSize(11))
	})
}
func settingControl(label string, line bool, control func()) {
	row := ui.Row().Style(style.Padding(12, 0), style.Gap(10))
	if line {
		row.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border))
	}
	row.Children(func() {
		ui.Text(label).Style(style.FontSize(12))
		ui.Spacer()
		control()
	})
}
