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

func fileKind(t session.Task) string {
	name := strings.ToLower(t.Source.Name)
	if strings.Contains(name, "movie") || strings.HasSuffix(name, ".mp4") || strings.HasSuffix(name, ".mkv") {
		return "movie"
	}
	if strings.Contains(name, "archive") || strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".tar") {
		return "archive"
	}
	return "file"
}

func fileSymbol(t session.Task, large bool) {
	kind := fileKind(t)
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

func (w *mainWindow) taskRow(t session.Task) {
	p := designTheme()
	row := ui.Row().Key(t.ID).Style(s.Padding(17, 17, 15, 17), s.Gap(12), s.Align(s.Start), s.Width(s.Fill), s.Height(102), s.NoShrink(true), s.BorderColor(p.line), s.BorderWidth(0, 0, 1, 0))
	row.Children(func() {
		ui.Box().Style(s.Margin(3, 0, 0, 0), s.NoShrink(true)).Children(func() { fileSymbol(t, false) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Text(t.Source.Name).Style(s.FontSize(12), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				ui.Text(taskPercent(t)).Style(s.FontSize(11), s.TextColor(p.muted))
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				text := bytes(t.Done) + " / " + bytes(t.Size)
				if t.Metadata == "" {
					text = locales.TransferWaitingFileList()
				}
				ui.Text(text).Style(s.FontSize(10), s.TextColor(p.muted))
				ui.Spacer()
				color := p.muted
				if t.Completed || t.Error != "" {
					color = taskColor(t.Phase)
				}
				ui.Text(phaseLabel(t.Phase)).Style(s.FontSize(10), s.TextColor(color))
			})
			ui.Box().Style(s.Margin(4, 0, 1, 0)).Children(func() {
				progressTrack(progress(t), taskColor(t.Phase), p.track, 3)
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				left, right := "↓ "+rate(t.DownRate)+"   ↑ "+rate(t.UpRate), eta(t)
				color := p.blue
				switch t.Phase {
				case "paused":
					left, right, color = locales.TransferPaused(), locales.TransferWaitingResume(), p.muted
				case "completed":
					left, right, color = locales.TransferFilesReady(), locales.SeedingGoalReached(), p.muted
				case "seeding":
					left = "↑ " + rate(t.UpRate)
					right = locales.SeedingRatioProgress(float64(t.Uploaded)/float64(max(1, t.TotalSize)), t.SeedRatio)
					color = p.muted
				case "error":
					left, right, color = taskError(t), locales.TransferRetryHint(), p.muted
				case "metadata":
					left, right, color = locales.TransferFetchingMetadata(), "", p.muted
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
		if t.Error != "" {
			icon = "alert"
		}
		compactIconButton(icon, locales.TransferActions(t.Source.Name), 23, 15, p.muted).OnClick(func() {
			if w.app == nil {
				return
			}
			if t.Phase == "completed" {
				w.reveal(t.Destination)
			} else {
				kind := session.CommandResume
				if t.Run && t.Error == "" {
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
			w.reveal(t.Destination)
		})
		m.Item(locales.TransferCopyMagnet()).OnClick(func() {
			w.copy(magnet(t))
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
