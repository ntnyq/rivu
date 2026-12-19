package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func fileKind(name string) string {
	name = strings.ToLower(name)
	if strings.Contains(name, "movie") || strings.HasSuffix(name, ".mp4") || strings.HasSuffix(name, ".mkv") {
		return "movie"
	}
	if strings.Contains(name, "archive") || strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".tar") {
		return "archive"
	}
	return "file"
}

func fileSymbol(name string, large bool) {
	kind := fileKind(name)
	color := s.Palette.Accent
	if kind == "movie" {
		color = s.Hex("#9263b7")
	}
	if kind == "archive" {
		color = s.Palette.TextMuted
	}
	width, height := float32(32), float32(39)
	if large {
		width, height = 40, 48
	}
	ui.Row().Style(s.Width(width), s.Height(height), s.NoShrink(true), s.Radius(5), s.BorderWidth(1), s.BorderColor(color.Alpha(.17)), s.Background(color.Alpha(.06)), s.Justify(s.Center)).Children(func() { glyph(kind, 20, color) })
}

func (w *mainWindow) taskRow(t taskListItem, p palette) {
	current := func() *session.Task {
		w.observe()
		if t.Index < len(w.snapshot.Tasks) && w.snapshot.Tasks[t.Index].ID == t.ID {
			return &w.snapshot.Tasks[t.Index]
		}
		return &session.Task{}
	}

	row := ui.Row().Key(t.ID).Style(s.Padding(17, 17, 15, 17), s.Gap(12), s.Align(s.Start), s.Width(s.Fill), s.Height(102), s.NoShrink(true), s.BorderColor(p.line), s.BorderWidth(0, 0, 1, 0))
	row.Children(func() {
		ui.Box().Style(s.Margin(3, 0, 0, 0), s.NoShrink(true)).Children(func() { fileSymbol(t.Name, false) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Text(t.Name).Style(s.FontSize(12), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).HighlightText(searchHighlight(w.search))
				ui.Text(func() string { return taskPercent(*current()) }).Style(s.FontSize(11), s.TextColor(p.muted))
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Text(func() string {
					task := current()
					if task.Metadata == "" {
						return locales.TransferWaitingFileList()
					}
					return bytes(task.Done) + " / " + bytes(task.Size)
				}).Style(s.FontSize(10), s.TextColor(p.muted))
				ui.Spacer()
				color := p.muted
				if t.Completed || t.Failed {
					color = taskColor(t.Phase)
				}
				ui.Text(phaseLabel(t.Phase)).Style(s.FontSize(10), s.TextColor(color))
			})
			ui.Box().Style(s.Margin(4, 0, 1, 0)).Children(func() {
				boundProgress(func() float64 { return progress(*current()) }, taskColor(t.Phase), p.track, 3)
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				var left, right func() string
				color := p.muted
				switch t.Phase {
				case session.PhasePaused:
					left, right = locales.TransferPaused, locales.TransferWaitingResume
				case session.PhaseCompleted:
					left, right = locales.TransferFilesReady, locales.SeedingGoalReached
				case session.PhaseSeeding:
					left = func() string { return "↑ " + rate(current().UpRate) }
					right = func() string {
						task := current()
						return locales.SeedingRatioProgress(float64(task.Uploaded)/float64(max(1, task.TotalSize)), task.SeedRatio)
					}
				case session.PhaseError:
					left, right = func() string { return taskError(*current()) }, locales.TransferRetryHint
				case session.PhaseMetadata:
					left, right = locales.TransferFetchingMetadata, func() string { return "" }
				default:
					color = p.blue
					left = func() string { task := current(); return "↓ " + rate(task.DownRate) + "   ↑ " + rate(task.UpRate) }
					right = func() string { return eta(*current()) }
				}
				ui.Text(left).Style(s.FontSize(10), s.TextColor(color), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				ui.Text(right).Style(s.FontSize(10), s.TextColor(p.muted))
			})
		})
		icon := "pause"
		if !t.Run {
			icon = "play"
		}
		if t.Phase == "completed" {
			icon = "folder"
		}
		if t.Failed {
			icon = "alert"
		}
		compactIconButton(icon, locales.TransferActions(t.Name), 23, 15, p.muted).OnClick(func() {
			if w.app == nil {
				return
			}
			if t.Phase == "completed" {
				w.reveal(current().Destination)
			} else {
				kind := session.CommandResume
				if t.Run && !t.Failed {
					kind = session.CommandPause
				}
				w.app.execute(session.Command{Kind: kind, IDs: []string{t.ID}})
			}
		})
	})
	row.ContextMenu(func(m *ui.Menu) {
		kind, label := session.CommandResume, locales.TransferResume()
		if t.Run {
			kind, label = session.CommandPause, locales.TransferPause()
		}
		m.Item(label).OnClick(func() {
			w.app.execute(session.Command{Kind: kind, IDs: []string{t.ID}})
		})
		m.Item(locales.FilesReveal(runtime.GOOS)).OnClick(func() {
			w.reveal(current().Destination)
		})
		m.Item(locales.TransferCopyMagnet()).OnClick(func() {
			w.copy(magnet(*current()))
		})
		m.Item(locales.TransferVerify()).OnClick(func() {
			w.app.execute(session.Command{Kind: session.CommandVerify, IDs: []string{t.ID}})
		})
		m.Item(locales.TransferStartFirst()).OnClick(func() {
			w.app.execute(session.Command{Kind: session.CommandStartFirst, IDs: []string{t.ID}})
		})
		m.Separator()
		m.Item(locales.TransferRemoveMenu()).OnClick(func() {
			w.selectOnly(t.ID)
			w.remove()
		})
	})
}

func compactPath(path string) string {
	if path == "" {
		return locales.TransferNotSelected()
	}
	if home, err := os.UserHomeDir(); err == nil && runtime.GOOS != "windows" {
		if relative, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(relative) {
			if relative == "." {
				return "~"
			}
			return filepath.Join("~", relative)
		}
	}
	return path
}
