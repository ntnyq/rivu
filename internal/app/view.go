package app

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

const defaultInspectorWidth float32 = 271

func (w *mainWindow) view() { themedView(w.renderMain) }
func (w *mainWindow) renderMain() {
	c := ui.Current()
	p := designTheme()
	c.Root().Style(s.Background(p.surface))
	tasks := ui.NewMemoFunc(func() []taskListItem { w.observe(); return w.visible() }, slices.Equal[[]taskListItem])
	tags := ui.NewMemoFunc(func() []string { w.observe(); return tagOptions(w.snapshot.Tasks) }, slices.Equal[[]string])
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.OnFileDrop(func(paths []string) {
		if w.app != nil && len(paths) > 0 {
			w.app.receive(paths)
		}
	})
	root.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			w.sidebar(p)
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.DynamicOn(func() float32 {
					w.observe()
					if w.sidebarHidden {
						return c.TitleBar().Get().Left
					}
					return -1
				}, func(inset float32) { w.toolbar(p, inset, tasks, tags) })
				ui.Split(w.inspectorWidth, func() {
					w.taskList(p, tasks)
				}, func() {
					ui.Show(func() bool { return c.Size().Get().Width >= 1060 }, func() { w.inspectorView(p, tags) })
				}).Second().Reset(defaultInspectorWidth).Limits(ui.SplitLimits{FirstMin: 420, SecondMin: defaultInspectorWidth, SecondMax: 540}).Gap(0).
					Collapsed(func() bool { w.observe(); return !w.inspector || c.Size().Get().Width < 1060 || w.chosen() == nil }).
					Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
			})
		})
		w.statusBar(p)
	})
	ui.Show(func() bool { w.observe(); return c.Size().Get().Width < 1060 && w.inspector && w.chosen() != nil }, func() {
		open := ui.NewSignal(true)
		ui.Watch(open.Get, func(v, _ bool) {
			if w.inspector != v {
				w.inspector = v
				w.refresh()
			}
		})
		ui.DialogBase(open, func(_, panel ui.Element) {
			panel.Style(s.Width(310), s.Height(550)).Children(func() {
				w.inspectorView(p, tags)
				actionButton("x", locales.TransferCloseDetails(), false).OnClick(func() { open.Set(false) })
			})
		})
	})
	w.palette()
	w.confirmations()
}

func (w *mainWindow) taskList(p palette, tasks *ui.Memo[[]taskListItem]) {
	ui.DynamicOn(func() int { w.observe(); return w.sort }, func(int) {
		ui.Row().Style(s.Height(38), s.NoShrink(true), s.Padding(0, 19), s.BorderColor(p.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(locales.TransferNameAndProgress()).Style(s.FontSize(10), s.TextColor(p.muted))
			ui.Spacer()
			labels := []string{locales.TransferDateAdded(), locales.TransferName(), locales.TransferProgressLabel(), locales.TransferStatus()}
			menuControl(locales.TransferSort(), locales.TransferSortLabel(labels[w.sort])).Menu(func(m *ui.Menu) {
				for i, label := range labels {
					m.Item(label).Checked(w.sort == i).OnClick(func() {
						w.sort = i
						w.refresh()
					})
				}
			})
		})
	})
	ui.Show(func() bool { return len(tasks.Get()) > 0 }, func() {
		w.listState = ui.List(tasks, func(t taskListItem) string { return t.ID }, func(t taskListItem, _ ui.ListRow) { w.taskRow(t, p) }).
			RowHeight(102).RowStyle(s.Of(s.Padding(0), s.Radius(0))).RowLabel(func(t taskListItem) string { return t.Name }).
			MoveAnimation(ui.Animation{Duration: 180 * time.Millisecond}).SelectMany(w.selected).OnActivate(func(t taskListItem) {
			w.selectOnly(t.ID)
			w.inspector = true
			w.refresh()
		})
		w.listState.Key("downloads").Style(s.Grow(1), s.MinHeight(0)).OnShortcut(0, ui.KeySpace, w.toggleSelected)
		ui.Row().Style(s.Height(64), s.NoShrink(true), s.Justify(s.Center), s.Gap(4)).Children(func() {
			glyph("plus", 13, p.muted)
			ui.Text(locales.TransferDropHint()).Style(s.FontSize(10), s.TextColor(p.muted))
		})
	}, func() {
		ui.DynamicOn(func() bool { w.observe(); return len(w.snapshot.Tasks) > 0 }, func(bool) { w.emptyDownloads(p) })
	})
}

func (w *mainWindow) emptyDownloads(p palette) {
	ui.Column().Key("empty-downloads").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			glyph("download", 44, p.blue)
			detail := locales.TransferEmptyHint()
			if len(w.snapshot.Tasks) > 0 {
				ui.Text(locales.TransferNoMatches()).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextAlign(s.Center))
				detail = locales.TransferNoMatchesHint()
			}
			ui.Text(detail).Style(s.FontSize(12), s.TextColor(p.muted), s.TextAlign(s.Center))
			actionButton("plus", locales.TransferAdd(), true).OnClick(func() {
				if w.app != nil {
					w.app.openAdd(nil)
				}
			})
		})
	})
}
