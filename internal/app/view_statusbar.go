package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) statusBar(p palette) {
	ui.Row().Style(s.Height(34), s.NoShrink(true), s.Padding(0, 15), s.Gap(22), s.Background(p.alt), s.BorderColor(p.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Gap(5)).Children(func() {
			glyph("arrow-down", 12, p.blue)
			ui.Text(func() string { w.observe(); return rate(w.snapshot.DownRate) }).Style(s.FontSize(10))
		})
		ui.Row().Style(s.Gap(5)).Children(func() {
			glyph("arrow-up", 12, p.muted)
			ui.Text(func() string { w.observe(); return rate(w.snapshot.UpRate) }).Style(s.FontSize(10), s.TextColor(p.muted))
		})
		ui.Spacer()
		ui.Show(func() bool { w.observe(); return w.snapshot.Error != "" && w.app != nil }, func() { ui.Button(locales.CommonReload()).OnClick(func() { w.app.command("reload") }) })
		ui.Text(func() string {
			w.observe()
			if w.snapshot.Error != "" {
				return problemText(w.snapshot.Issue, w.snapshot.Error)
			}
			if w.status == locales.CommonReady() {
				return ""
			}
			return w.status
		}).Role(ui.RoleStatus).Style(s.SingleLine(true), s.MinWidth(0), s.FontSize(10), s.TextColor(func() s.Color {
			w.observe()
			if w.failed || w.snapshot.Error != "" {
				return s.Palette.Danger
			}
			return p.muted
		}))
		type status struct{ slow, connected bool }
		ui.DynamicOn(func() status {
			w.observe()
			for i := range w.snapshot.Tasks {
				if w.snapshot.Tasks[i].Peers > 0 {
					return status{w.snapshot.SlowMode, true}
				}
			}
			return status{w.snapshot.SlowMode, false}
		}, func(state status) {
			color := p.muted
			if state.slow {
				color = p.blue
			}
			limit := ui.Row().Style(s.Gap(5)).Focusable().Label(locales.TransferSpeedLimit())
			limit.Children(func() {
				glyph("gauge", 13, color)
				ui.Text(locales.TransferSpeedLimit()).Style(s.FontSize(10), s.TextColor(color))
			})
			limit.OnClick(func() {
				if w.app != nil {
					w.app.slowMode()
				}
			})
			network := locales.TrackerWaiting()
			dot := p.muted
			if state.connected {
				network = locales.TransferPeersConnected()
				dot = p.green
			}
			ui.Row().Style(s.Gap(5)).Children(func() {
				ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(dot))
				ui.Text(network).Style(s.FontSize(10), s.TextColor(p.muted))
			})
		})
	})
}
