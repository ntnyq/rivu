package app

import (
	"fmt"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func (a *application) configureTray() {
	if !a.store.Snapshot().Tray {
		if a.panel != nil {
			a.panel.Close()
		}
		a.destroyTray()
		return
	}
	if a.tray != nil {
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), IconIsTemplate: true, ToolTip: appName})
	if err != nil {
		a.report(err)
		return
	}
	a.tray = tray
	menu := mygo.NewMenu([]*mygo.MenuItem{a.menuItem("main"), a.menuItem("add"), mygo.Separator(), a.menuItem("pauseAll"), a.menuItem("resumeBatch"), a.menuItem("slow"), a.menuItem("settings"), mygo.Separator(), a.menuItem("quit")})
	if runtime.GOOS == "linux" {
		tray.SetMenu(menu)
	} else {
		click := a.togglePanel
		cancelClick := func() {}
		if interval := trayDoubleClickInterval(); interval > 0 {
			gesture := &trayClickGesture{
				interval: interval,
				single:   a.togglePanel,
				double: func() {
					a.closePanel()
					a.openWindow()
				},
				after: func(delay time.Duration, fn func()) func() {
					timer := time.AfterFunc(delay, func() { mygo.RunOnMain(fn) })
					return func() { timer.Stop() }
				},
			}
			click, cancelClick = gesture.click, gesture.cancel
		}
		a.cancelTrayClick = cancelClick
		tray.OnClick(click)
		tray.OnRightClick(func() {
			cancelClick()
			if a.panel != nil {
				a.panel.Close()
			}
			tray.SetMenu(menu)
			defer tray.SetMenu(nil)
			tray.PopUpMenu()
		})
	}
}

func (a *application) destroyTray() {
	if a.cancelTrayClick != nil {
		a.cancelTrayClick()
		a.cancelTrayClick = nil
	}
	if a.tray != nil {
		a.tray.Destroy()
		a.tray = nil
	}
}

// Panel dimensions are in logical pixels. The panel grows with its preview rows
// instead of reserving a full list for an empty session.
const (
	trayWidth           = 360
	trayRowHeight       = 71
	trayEmptyHeight     = 72
	trayChromeHeight    = 232
	trayAttentionHeight = 40
)

type trayPresentation struct {
	tasks             []session.Task
	active, attention int
	hasBatch          bool
}

func presentTray(snapshot session.Snapshot) trayPresentation {
	var p trayPresentation
	for _, t := range snapshot.Tasks {
		p.hasBatch = p.hasBatch || t.Batch
		if t.Error != "" {
			p.attention++
		}
		if t.Run && t.Error == "" && !t.Removing {
			p.active++
		}
		if len(p.tasks) < 4 && t.Phase != "completed" && t.Error == "" && !t.Removing {
			p.tasks = append(p.tasks, t)
		}
	}
	return p
}

func (p trayPresentation) height() int {
	height := trayChromeHeight + len(p.tasks)*trayRowHeight
	if len(p.tasks) == 0 {
		height += trayEmptyHeight
	}
	if p.attention > 0 {
		height += trayAttentionHeight
	}
	return height
}

func (a *application) togglePanel() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.openPanel(true)
}

func (a *application) openPanel(focusable bool) {
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray: a.tray, Placement: mygo.PlacementBottom, Gap: 4,
		Width: trayWidth, Height: presentTray(a.snapshot).height(),
		Focusable: focusable, Shadow: true, Popover: true, Content: ui.View(a.trayView),
	})
	a.panel.OnClosed(func() { a.panel = nil })
}

func (a *application) closePanel() {
	if a.panel != nil {
		a.panel.Close()
	}
}

func (a *application) trayView() { themedView(func() { a.panelRevision.observe(); a.renderTray() }) }
func (a *application) renderTray() {
	c := ui.Current()
	p := designTheme()
	preview := presentTray(a.snapshot)
	c.Root().Style(s.Background(s.Transparent))
	// AppKit supplies the arrow and outer shape. Tint its material so desktop
	// wallpaper does not swamp the UI through fully transparent content.
	background := p.sidebar
	if c.Vibrancy().Get() {
		background = background.Alpha(.96)
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(background), s.Padding(18, 16, 11, 16), s.Gap(0)).Children(func() {
		ui.Row().Style(s.Height(17), s.NoShrink(true)).Children(func() {
			ui.Text("Rivu").Style(s.FontSize(14), s.FontWeight(600))
			ui.Spacer()
			ui.Text(locales.TrayActiveCount(preview.active)).Style(s.FontSize(10), s.TextColor(p.muted))
		})
		ui.Row().Style(s.Height(94), s.NoShrink(true), s.Padding(22, 0, 19, 0), s.Gap(20)).Children(func() {
			for i, v := range []struct {
				label, icon string
				value       float64
			}{{locales.TransferDownload(), "arrow-down", a.snapshot.DownRate}, {locales.TransferUpload(), "arrow-up", a.snapshot.UpRate}} {
				col := ui.Column().Style(s.Width(154), s.NoShrink(true), s.Gap(7))
				if i == 1 {
					col.Style(s.Padding(0, 0, 0, 19), s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.line))
				}
				col.Children(func() {
					ui.Row().Style(s.Gap(4)).Children(func() {
						glyph(v.icon, 12, p.muted)
						ui.Text(v.label).Style(s.FontSize(10), s.TextColor(p.muted))
					})
					number, unit := rateParts(v.value)
					ui.Row().Style(s.Gap(4), s.Align(s.End)).Children(func() {
						ui.Text(number).Style(s.FontSize(28), s.FontWeight(550))
						ui.Text(unit).Style(s.FontSize(11), s.TextColor(p.muted), s.Padding(0, 0, 4, 0))
					})
				})
			}
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(0)).Children(func() {
				for _, t := range preview.tasks {
					ui.Row().Key(t.ID).Style(s.Height(trayRowHeight), s.NoShrink(true), s.Align(s.Start), s.Padding(12, 0), s.Gap(8), s.BorderColor(p.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
						body := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Focusable().Label(t.Source.Name)
						body.Children(func() {
							ui.Text(t.Source.Name).Style(s.FontSize(11), s.FontWeight(550), s.SingleLine(true))
							progressTrack(progress(t), p.blue, p.track, 3)
							ui.Row().Children(func() {
								ui.Textf("%s · %s", taskPercent(t), phaseLabel(t.Phase)).Style(s.FontSize(10), s.TextColor(p.muted))
								ui.Spacer()
								speed := "—"
								if t.Run {
									speed = rate(t.DownRate)
									if t.Phase == "seeding" {
										speed = "↑ " + rate(t.UpRate)
									}
								}
								ui.Text(speed).Style(s.FontSize(10), s.TextColor(p.muted))
							})
						})
						body.OnClick(func() {
							a.closePanel()
							w := a.openWindow()
							w.dispatch(func() { w.selectOnly(t.ID) })
						})
						kind, icon := session.CommandResume, "play"
						if t.Run {
							kind, icon = session.CommandPause, "pause"
						}
						compactIconButton(icon, locales.TrayControl(t.Source.Name), 23, 15, p.muted).OnClick(func() {
							a.execute(session.Command{Kind: kind, IDs: []string{t.ID}})
						})
					})
				}
				if len(preview.tasks) == 0 {
					message := locales.TrayEmpty()
					if len(a.snapshot.Tasks) > 0 {
						message = locales.TrayNoActive()
					}
					ui.Row().Style(s.Height(trayEmptyHeight), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
						ui.Text(message).Style(s.FontSize(12), s.TextColor(p.muted), s.TextAlign(s.Center))
					})
				}
				if preview.attention > 0 {
					row := ui.Row().Style(s.Height(trayAttentionHeight), s.NoShrink(true), s.Padding(12, 0, 5, 0), s.Gap(5)).Focusable().Label(locales.TrayViewAttention())
					row.Children(func() {
						glyph("alert", 13, p.orange)
						ui.Text(locales.TrayAttentionCount(preview.attention)).Style(s.FontSize(10), s.TextColor(p.orange))
					})
					row.OnClick(func() {
						a.closePanel()
						w := a.openWindow()
						w.dispatch(func() { w.filter = 5 })
					})
				}
			})
		})
		ui.Row().Style(s.Height(58), s.NoShrink(true), s.Gap(8), s.Padding(15, 0, 13, 0)).Children(func() {
			label, kind, icon := locales.TransferPauseAll(), session.CommandPauseAll, "pause"
			if preview.hasBatch {
				label, kind, icon = locales.TransferResumeBatch(), session.CommandResumeBatch, "play"
			}
			actionButton(icon, label, false).Style(s.FontSize(10), s.Height(30), s.Grow(1)).Disabled(preview.active == 0 && !preview.hasBatch).OnClick(func() {
				a.execute(session.Command{Kind: kind})
			})
			limit := actionButton("gauge", locales.TransferSpeedLimit(), false).Style(s.FontSize(10), s.Height(30), s.Grow(1))
			if a.snapshot.SlowMode {
				limit.Style(s.TextColor(p.blue), s.Background(p.soft))
			}
			limit.OnClick(func() {
				a.slowMode()
			})
		})
		ui.Row().Style(s.Height(34), s.NoShrink(true), s.Gap(7), s.Padding(10, 0, 0, 0), s.BorderColor(p.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			open := ui.Row().Style(s.Grow(1), s.Gap(4)).Focusable().Label(locales.TrayOpenWindow())
			open.Children(func() {
				ui.Text(locales.TrayOpenWindow()).Style(s.FontSize(11), s.TextColor(p.blue))
				ui.Text(shortcutHint(runtime.GOOS, "1")).Style(s.FontSize(10), s.TextColor(p.muted))
			})
			open.OnClick(func() {
				a.closePanel()
				a.openWindow()
			})
			compactIconButton("plus", locales.TransferAdd(), 25, 15, p.muted).OnClick(func() {
				a.closePanel()
				a.openAdd(nil)
			})
			compactIconButton("settings", locales.SettingsLabel(), 25, 15, p.muted).OnClick(func() {
				a.closePanel()
				a.openSettings()
			})
		})
	})
}
func rateParts(v float64) (string, string) {
	if v >= 1000000 {
		return fmt.Sprintf("%.1f", v/1000000), "MB/s"
	}
	return fmt.Sprintf("%.0f", v/1000), "KB/s"
}
