package app

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func (w *mainWindow) toolbar(p palette, inset float32, tasks *ui.Memo[[]session.Task]) {
	left := float32(20)
	if w.sidebarHidden {
		left += inset
	}
	ui.Row().Style(s.Height(69), s.NoShrink(true), s.Padding(0, 20, 0, left), s.Gap(10), s.Background(p.alt), s.BorderColor(p.line), s.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		if w.sidebarHidden {
			iconButton("sidebar", locales.SidebarExpand()).OnClick(func() {
				w.sidebarHidden = false
				w.refresh()
			})
		}
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(func() string { w.observe(); return filterLabels()[w.filter] }).Style(s.FontSize(15), s.FontWeight(s.Bold))
			ui.Text(func() string { return locales.TransferCount(len(tasks.Get())) }).Style(s.FontSize(10), s.TextColor(p.muted))
		})
		ui.Spacer()
		ui.Dynamic(func() {
			w.observe()
			tags := []string{""}
			for _, task := range w.snapshot.Tasks {
				for _, tag := range task.Tags {
					if !slices.Contains(tags, tag) {
						tags = append(tags, tag)
					}
				}
			}
			label := w.tagFilter
			if label == "" {
				label = locales.TransferAllTags()
			}
			menuControl(locales.TransferFilterTag(), label).Style(s.Width(95)).Menu(func(m *ui.Menu) {
				for _, tag := range tags {
					label := tag
					if label == "" {
						label = locales.TransferAllTags()
					}
					m.Item(label).Checked(w.tagFilter == tag).OnClick(func() {
						w.tagFilter = tag
						w.refresh()
					})
				}
			})
		})
		iconButton("plus", locales.TransferAdd()).OnClick(func() {
			if w.app == nil {
				return
			}
			w.app.openAdd(nil)
		})
		disabled := func() bool { w.observe(); return w.chosen() == nil }
		iconButton("pause", locales.TransferToggleSelected()).Disabled(disabled).OnClick(func() {
			w.toggleSelected()
		})
		iconButton("trash", locales.TransferRemoveSelected()).Disabled(disabled).OnClick(func() {
			w.remove()
		})
		ui.Box().Style(s.Width(1), s.Height(18), s.Background(p.line))
		ui.Row().Style(s.Width(164), s.Height(29), s.Padding(0, 8), s.Gap(6), s.Radius(7), s.Background(p.track.Alpha(.65))).Children(func() {
			glyph("search", 14, p.muted)
			ui.TextInput(w.search).Placeholder(locales.TransferSearch()).Label(locales.TransferSearch()).Style(s.Grow(1), s.MinWidth(0), s.FontSize(11), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Padding(0))
		})
		iconButton("panel", locales.TransferToggleDetails()).Disabled(disabled).OnClick(func() {
			w.inspector = !w.inspector
			w.refresh()
		})
	})
}
