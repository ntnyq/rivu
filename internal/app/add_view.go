package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

func (d *addWindow) view() { themedView(func() { d.observe(); d.renderAdd() }) }
func (d *addWindow) renderAdd() {
	input := draftSignal(&d.input)
	c := ui.Current()
	p := designTheme()
	c.Root().Style(s.Background(p.alt))
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Padding(25, 26, 20, 26), s.Gap(13), s.BorderColor(p.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(s.Width(43), s.Height(43), s.Radius(11), s.Background(p.soft), s.Justify(s.Center)).Children(func() { glyph("download", 24, p.blue) })
			ui.Column().Style(s.Gap(5)).Children(func() {
				ui.Text(locales.TransferAdd()).Style(s.FontSize(17), s.FontWeight(s.Bold))
				ui.Text(locales.ImportSubtitle()).Style(s.FontSize(11), s.TextColor(p.muted))
			})
			ui.Spacer()
			iconButton("x", locales.ImportClose()).OnClick(func() {
				d.win.Close()
			})
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Padding(23, 26), s.Gap(12)).Children(func() {
				ui.Text(locales.ImportSources()).Style(s.FontSize(12), s.FontWeight(s.Bold))
				ui.TextArea(input).Placeholder(locales.ImportSourcesPlaceholder()).Label(locales.ImportSourcesLabel()).Style(s.Height(62), s.FontSize(12)).Disabled(d.task.Running())
				ui.Text(locales.ImportLocalFilesHint()).Style(s.FontSize(10), s.TextColor(p.muted))
				ui.Row().Style(s.Gap(8)).Children(func() {
					actionButton("folder", locales.ImportChooseFilesMenu(), false).Style(s.FontSize(11)).Disabled(d.task.Running()).OnClick(func() {
						d.pickTorrents()
					})
					actionButton("clipboard", locales.ImportPaste(), false).Style(s.FontSize(11)).Disabled(d.task.Running()).OnClick(func() {
						d.paste()
					})
					ui.Spacer()
					actionButton("search", locales.ImportReview(), false).Style(s.FontSize(11), s.TextColor(p.blue)).Disabled(d.task.Running()).OnClick(func() {
						d.prepare()
					})
				})
				if d.task.Running() {
					ui.Button(locales.ImportCancelPreview()).OnClick(func() {
						d.task.Cancel()
						d.job = ""
						d.report(locales.CommonCanceled(), nil)
					})
				}
				for i := range d.items {
					item := &d.items[i]
					ui.Column().Key(i).Style(s.Gap(12), s.Padding(12, 0), s.BorderColor(p.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
						ui.Row().Style(s.Gap(10)).Children(func() {
							fileSymbol(item.source.Name, false)
							ui.Column().Style(s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Text(item.source.Name).Style(s.FontSize(12), s.FontWeight(s.Bold), s.MaxLines(2))
								ui.Text(locales.ImportFileCount(len(item.source.Files))).Style(s.FontSize(10), s.TextColor(p.muted))
							})
						})
						if item.error != "" {
							ui.Text(problemText(item.issue, item.error)).Style(s.TextColor(s.Palette.Danger), s.FontSize(11))
							return
						}
						if item.submitted {
							ui.Text(locales.ImportAdded()).Style(s.FontSize(11), s.TextColor(p.green))
							return
						}
						if len(item.source.Files) == 0 {
							ui.Text(locales.ImportMetadataHint()).Style(s.FontSize(11), s.TextColor(p.muted))
						} else {
							ui.Column().Style(s.Padding(4, 11), s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line), s.Radius(7)).Children(func() {
								fileTree(item.source.Files, &item.tree, !d.task.Running(), func(indices []int, priority int) {
									for _, index := range indices {
										item.source.Files[index].Priority = priority
									}
								})
							})
						}
						if item.source.HasWebSeeds {
							ui.Checkbox(draftSignal(&item.allowWebSeeds), locales.ImportAllowWebSeeds()).Style(s.FontSize(11)).Disabled(d.task.Running())
							ui.Text(locales.ImportWebSeedsHint()).Style(s.FontSize(10), s.TextColor(p.muted))
						}
					})
				}
				ui.Text(locales.ImportSaveTo()).Style(s.FontSize(12), s.FontWeight(s.Bold), s.Padding(11, 0, 0, 0))
				ui.Row().Style(s.Gap(10)).Children(func() {
					ui.TextInput(draftSignal(&d.destination)).Label(locales.FilesSaveLocation()).Style(s.FontSize(12), s.Grow(1))
					actionButton("folder", locales.CommonChoose(), false).Style(s.FontSize(11)).Disabled(d.task.Running()).OnClick(func() {
						d.pickFolder()
					})
				})
				if d.spaceError != "" {
					ui.Text(d.spaceError).Style(s.FontSize(10), s.TextColor(s.Palette.Danger))
				} else if d.free > 0 {
					ui.Text(locales.ImportAvailableSpace(bytes(d.free))).Style(s.FontSize(10), s.TextColor(p.muted))
				}
				ui.Checkbox(draftSignal(&d.adoptExisting), locales.ImportAdoptExisting()).Style(s.FontSize(11)).Disabled(d.task.Running())
				d.tags.field(nil, func() []string {
					if d.app == nil {
						return nil
					}
					return tagOptions(d.app.snapshot.Tasks)
				})
				ui.Checkbox(draftSignal(&d.start), locales.ImportStartImmediately()).Style(s.FontSize(12)).Disabled(d.task.Running())
				ui.Text(seedingSummary(d.settings.SeedRatio, d.settings.SeedLimitSeconds)).Style(s.FontSize(10), s.TextColor(p.muted))
				if d.status != "" {
					color := p.muted
					if d.failed {
						color = s.Palette.Danger
					}
					ui.Text(d.status).Style(s.FontSize(11), s.TextColor(color), s.MaxLines(3))
				}
			})
		})
		valid := false
		for _, item := range d.items {
			if item.error == "" && !item.submitted {
				valid = true
			}
		}
		ui.Row().Style(s.Padding(15, 25), s.Gap(9), s.BorderColor(p.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Spacer()
			actionButton("x", locales.CommonCancel(), false).Style(s.FontSize(12)).OnClick(func() {
				d.win.Close()
			})
			actionButton("plus", locales.TransferAdd(), true).Style(s.FontSize(12)).Disabled(func() bool { return !valid || d.task.Running() || input.Get() != d.preparedInput }).OnClick(func() {
				d.submit()
			})
		})
	})
}
