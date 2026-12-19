package app

import (
	"fmt"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) sidebar(p palette) {
	c := ui.Current()
	type sidebarState struct {
		bar         ui.TitleBar
		filter      int
		counts      [6]int
		path        string
		free, total int64
		hidden      bool
	}
	ui.DynamicOn(func() sidebarState {
		w.observe()
		if w.sidebarHidden {
			return sidebarState{hidden: true}
		}
		state := sidebarState{bar: c.TitleBar().Get(), filter: w.filter, path: w.settings.Destination, free: w.diskFree, total: w.diskTotal}
		for i := range w.snapshot.Tasks {
			for j := range state.counts {
				if matches(w.snapshot.Tasks[i], j) {
					state.counts[j]++
				}
			}
		}
		return state
	}, func(state sidebarState) {
		if state.hidden {
			return
		}
		bar := state.bar
		ui.Column().Style(s.Width(191), s.NoShrink(true), s.Background(p.sidebar), s.BorderColor(p.line), s.BorderWidth(0, 1, 0, 0)).Children(func() {
			if bar.Height > 0 {
				ui.Row().Style(s.Height(bar.Height), s.NoShrink(true), s.Padding(0, 12, 0, bar.Left)).DragWindow().Children(func() {
					ui.Spacer()
					iconButton("sidebar", locales.SidebarCollapse()).OnClick(func() {
						w.sidebarHidden = true
						w.refresh()
					})
				})
			}
			height := float32(56)
			if bar.Height == 0 {
				height = 69
			}
			ui.Row().Style(s.Height(height), s.NoShrink(true), s.Padding(0, 12, 0, 18), s.Gap(8)).DragWindow().Children(func() {
				ui.Image(appMark).Style(s.Width(32), s.Height(32))
				ui.Text("Rivu").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Spacer().DragWindow()
				if bar.Height == 0 {
					iconButton("sidebar", locales.SidebarCollapse()).OnClick(func() { w.sidebarHidden = true; w.refresh() })
				}
			})
			ui.Column().Style(s.Padding(16, 12, 0, 12), s.Gap(3)).Children(func() {
				ui.Text(locales.SidebarLibrary()).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(p.muted), s.Padding(0, 10, 8, 10))
				icons := []string{"grid", "arrow-down", "arrow-up", "check", "pause", "alert"}
				for i, label := range filterLabels() {
					count := state.counts[i]
					selected := state.filter == i
					bg, ink, iconColor := s.Transparent, p.text, p.blue
					if i == 5 {
						iconColor = p.orange
					}
					if selected {
						bg = p.blue
						if ui.Untrack(func() bool { return c.Theme().Dark }) {
							bg = s.Hex("#176dcf")
						}
						ink = s.Hex("#ffffff")
						iconColor = ink
					}
					row := ui.Row().Key(label).Style(s.Height(35), s.Width(s.Fill), s.Padding(0, 11), s.Gap(10), s.Radius(7), s.Background(bg)).Focusable().Label(label)
					if !selected {
						row.Style(s.Hover(s.Background(p.track)))
					}
					row.Children(func() {
						glyph(icons[i], 17, iconColor)
						ui.Text(label).Style(s.FontSize(12), s.TextColor(ink))
						ui.Spacer()
						color := p.muted
						if selected {
							color = ink
						}
						ui.Text(fmt.Sprint(count)).Style(s.FontSize(11), s.TextColor(color))
					})
					choose := func() { w.filter = i; w.refresh() }
					row.OnClick(choose).OnShortcut(0, ui.KeyEnter, choose)
				}
			})
			ui.Spacer()
			ui.Column().Style(s.Padding(20, 18, 6, 18), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					glyph("drive", 17, p.muted)
					ui.Column().Style(s.Gap(5), s.MinWidth(0)).Children(func() {
						ui.Text(locales.SidebarDownloadLocation()).Style(s.FontSize(11))
						ui.Text(compactPath(state.path)).Style(s.FontSize(9), s.SingleLine(true), s.TextColor(p.muted)).TruncateStart().
							Tooltip(state.path)
					})
				})
				if state.total > 0 {
					ui.Text(locales.SidebarAvailableSpace(bytes(state.free))).Style(s.FontSize(9), s.TextColor(p.muted))
					progressTrack(1-float64(state.free)/float64(state.total), p.muted.Alpha(.5), p.track, 3)
				} else {
					ui.Box().Style(s.Height(3), s.Background(p.track), s.Radius(3))
				}
				settings := navigationButton(locales.SettingsLabel(), false, p).Style(s.Margin(0, -6)).Children(func() {
					glyph("settings", 17, p.text)
					ui.Text(locales.SettingsLabel()).Style(s.FontSize(12))
					ui.Spacer()
					ui.Text(shortcutHint(runtime.GOOS, ",")).Style(s.FontSize(11), s.TextColor(p.muted))
				})
				settings.OnClick(func() {
					if w.app != nil {
						w.app.openSettings()
					}
				})
			})
		})
	})
}
