package app

import (
	"fmt"
	"net/url"
	"runtime"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

// Keep the editor, scroll position and file tree mounted across speed updates.
func (w *mainWindow) inspectorView(p palette, tags *ui.Memo[[]string]) {
	type selection struct {
		id  string
		tab int
	}
	current := ui.NewMemo(func() *session.Task {
		w.observe()
		if t := w.chosen(); t != nil {
			return t
		}
		return &session.Task{}
	})
	ui.DynamicOn(func() selection {
		return selection{current.Get().ID, w.tab}
	}, func(sel selection) {
		if sel.id != "" {
			w.renderInspector(p, tags, current)
		}
	})
}

func (w *mainWindow) renderInspector(p palette, tags *ui.Memo[[]string], current *ui.Memo[*session.Task]) {
	ui.Column().Role(ui.RoleGroup).Label(locales.TransferDetails()).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(22, 18), s.Gap(0), s.Background(p.alt), s.BorderColor(p.line), s.BorderWidth(0, 0, 0, 1)).Children(func() {
		t := current.Peek()
		id := t.ID
		type heading struct {
			name     string
			phase    session.Phase
			size     int64
			metadata bool
		}
		ui.DynamicOn(func() heading {
			task := current.Get()
			return heading{task.Source.Name, task.Phase, task.TotalSize, task.Metadata != ""}
		}, func(h heading) {
			ui.Row().Style(s.Height(48)).Children(func() {
				fileSymbol(h.name, true)
				ui.Spacer()
				ui.Text(phaseLabel(h.phase)).Style(s.FontSize(10), s.TextColor(taskColor(h.phase)), s.Padding(4, 7), s.Radius(5), s.Background(p.soft))
			})
			ui.Text(h.name).Style(s.FontSize(14), s.FontWeight(600), s.MaxLines(3), s.Padding(17, 0, 6, 0))
			subtitle := locales.TransferFileSummary(bytes(h.size))
			if !h.metadata {
				subtitle = locales.TransferWaitingMetadata()
			}
			ui.Text(subtitle).Style(s.FontSize(10), s.TextColor(p.muted))
		})
		ui.Row().Style(s.Height(28), s.NoShrink(true), s.Padding(2), s.Gap(3), s.Radius(6), s.Background(p.track), s.Margin(22, 0)).Children(func() {
			for i, label := range []string{locales.TransferOverview(), locales.FilesTitle(), locales.CommonConnections()} {
				tab := ui.Row().Style(s.Grow(1), s.Height(24), s.Radius(4), s.Justify(s.Center)).Focusable().Label(label)
				if w.tab == i {
					tab.Style(s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.line))
				}
				tab.Children(func() { ui.Text(label).Style(s.FontSize(10)) })
				tab.OnClick(func() {
					w.tab = i
					w.refresh()
				})
			}
		})
		if w.tab == 1 {
			if w.fileTask != t.ID {
				w.fileTask = t.ID
				w.fileState = fileTreeState{}
			}
			files := ui.NewMemoFunc(func() []session.File {
				if task := current.Get(); task.Metadata != "" {
					return task.Source.Files
				}
				return nil
			}, slices.Equal[[]session.File])
			ui.Dynamic(func() {
				items := files.Get()
				if len(items) == 0 {
					ui.Text(locales.FilesPendingMetadata())
					return
				}
				ui.Text(locales.FilesBoundaryHint()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				fileTree(items, &w.fileState, w.app != nil, func(indices []int, priority int) {
					w.app.execute(session.Command{Kind: session.CommandPriority, IDs: []string{id}, FileIndices: indices, Priority: priority})
				}).Style(s.Grow(1), s.Shrink(1), s.MinHeight(0))
			})
			return
		}

		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(0)).Children(func() {
				switch w.tab {
				case 0:
					w.overview(id, p, current)
					if w.tagsTask != id {
						w.tagsTask = id
						w.tagsDraft = tagDraft{}
					}
					w.tagsDraft.field(t.Tags, tags.Get)
					ui.Button(locales.TransferSaveTags()).Disabled(w.app == nil).OnClick(func() {
						w.app.execute(session.Command{Kind: session.CommandTags, IDs: []string{id}, Tags: w.tagsDraft.commit()})
					})
					ui.Button(locales.TransferChangeLocation()).Disabled(func() bool { return w.app == nil || current.Get().Metadata == "" }).OnClick(func() { w.chooseRelocation(id) })
					ui.DynamicOn(func() string {
						t := current.Get()
						if t.Error == "" {
							return ""
						}
						return taskError(*t)
					}, func(message string) {
						if message == "" {
							return
						}
						ui.Text(message).Style(s.FontSize(11), s.TextColor(p.orange), s.Padding(12), s.Radius(7), s.Background(p.orange.Alpha(.09)))
						ui.Button(locales.TransferRetry()).Disabled(w.app == nil).OnClick(func() {
							w.app.execute(session.Command{Kind: session.CommandResume, IDs: []string{id}})
						})
					})
				case 2:
					w.connections(id, p, current)
				}
			})
		})
	})
}

func (w *mainWindow) overview(id string, p palette, current *ui.Memo[*session.Task]) {
	ui.Text(locales.TransferProgress()).Style(s.FontSize(10), s.TextColor(p.muted))
	ui.Row().Style(s.Gap(2), s.Align(s.End), s.Padding(8, 0, 9, 0)).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%.1f", progress(*current.Get())*100) }).Style(s.FontSize(26), s.FontWeight(600))
		ui.Text("%").Style(s.FontSize(13), s.TextColor(p.muted))
	})
	ui.DynamicOn(func() session.Phase { return current.Get().Phase }, func(phase session.Phase) {
		boundProgress(func() float64 { return progress(*current.Get()) }, taskColor(phase), p.track, 4)
	})
	ui.Text(func() string { t := current.Get(); return bytes(t.Done) + " / " + bytes(t.Size) }).Style(s.FontSize(10), s.TextColor(p.muted), s.Padding(9, 0, 0, 0))
	ui.Row().Style(s.Gap(20), s.Padding(22, 0, 18, 0)).Children(func() {
		inspectorRate(locales.TransferDownloadSpeed(), func() float64 { return current.Get().DownRate }, p.blue, p.muted)
		inspectorRate(locales.TransferUploadSpeed(), func() float64 { return current.Get().UpRate }, p.text, p.muted)
	})
	ui.Column().Style(s.Padding(14, 0, 0, 0), s.BorderColor(p.line), s.Gap(12), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		detail := func(label string, value func() string) {
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Text(label).Style(s.FontSize(10), s.TextColor(p.muted))
				ui.Spacer()
				ui.Text(value).Style(s.FontSize(10))
			})
		}
		detail(locales.TransferTimeRemaining(), func() string { return eta(*current.Get()) })
		detail(locales.TransferUploaded(), func() string { return bytes(current.Get().Uploaded) })
		detail(locales.TransferShareRatio(), func() string {
			t := current.Get()
			return fmt.Sprintf("%.2f", float64(t.Uploaded)/float64(max(1, t.TotalSize)))
		})
		detail(locales.TransferConnectedPeers(), func() string { return fmt.Sprint(current.Get().Peers) })
		detail(locales.TransferDateAdded(), func() string { return current.Get().Added.Format("01-02 15:04") })
	})
	ui.Column().Style(s.Margin(17, 0, 0, 0), s.Padding(17, 0, 0, 0), s.BorderColor(p.line), s.Gap(10), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Text(locales.FilesSaveLocation()).Style(s.FontSize(10), s.TextColor(p.muted))
		loc := ui.Row().Style(s.Gap(7)).Focusable().Label(locales.FilesReveal(runtime.GOOS))
		loc.Children(func() {
			glyph("folder", 15, p.blue)
			ui.Text(func() string { return compactPath(current.Get().Destination) }).Style(s.FontSize(10), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).TruncateStart().Tooltip(func() string { return current.Get().Destination })
			glyph("external", 15, p.blue)
		})
		loc.OnClick(func() { w.reveal(current.Peek().Destination) })
	})
	type seedPolicy struct {
		ratio float64
		limit int64
		super bool
	}
	ui.DynamicOn(func() seedPolicy {
		t := current.Get()
		return seedPolicy{t.SeedRatio, t.SeedLimitSeconds, t.SuperSeeding}
	}, func(policy seedPolicy) {
		seed := locales.SeedingKeep()
		if policy.ratio == 0 {
			seed = locales.SeedingStopAfterDownload()
		}
		note := locales.SeedingForever()
		if policy.ratio == 0 {
			note = ""
		}
		if policy.ratio > 0 {
			note = locales.SeedingRatioGoal(policy.ratio)
		}
		ui.Text(seed+"\n"+note).Style(s.FontSize(10), s.TextColor(p.muted), s.Padding(18, 0, 0, 0))
		change := actionButton("settings", locales.SeedingPolicy(), false).Style(s.FontSize(10), s.TextColor(p.blue), s.Margin(10, 0)).Disabled(w.app == nil)
		change.Menu(func(m *ui.Menu) {
			for _, v := range []struct {
				label string
				ratio float64
			}{{locales.SeedingStopOnCompletion(), 0}, {locales.SeedingRatioTwo(), 2}, {locales.SeedingForever(), -1}} {
				m.Item(v.label).OnClick(func() {
					w.app.execute(session.Command{Kind: session.CommandSeedRatio, IDs: []string{id}, Ratio: v.ratio})
				})
			}
			m.Separator()
			m.Item(locales.SeedingSuperSeeding()).Checked(policy.super).OnClick(func() {
				w.app.execute(session.Command{Kind: session.CommandSuperSeeding, IDs: []string{id}, SuperSeeding: !policy.super})
			})
		})
		ui.Text(func() string { return locales.SeedingElapsed(float64(current.Get().SeedSeconds) / 3600) }).Style(s.FontSize(10), s.TextColor(p.muted))
		durationLabel := locales.SeedingUnlimitedDuration()
		if policy.limit > 0 {
			durationLabel = locales.SeedingDurationLimit(float64(policy.limit) / 3600)
		}
		menuControl(locales.SeedingDuration(), durationLabel).Disabled(w.app == nil).Menu(func(m *ui.Menu) {
			for _, hours := range []int64{0, 1, 24, 72} {
				label := locales.SeedingUnlimitedDuration()
				if hours > 0 {
					label = locales.SeedingDurationLimit(float64(hours))
				}
				m.Item(label).Checked(policy.limit == hours*3600).OnClick(func() {
					w.app.execute(session.Command{Kind: session.CommandSeedDuration, IDs: []string{id}, SeedLimitSeconds: hours * 3600})
				})
			}
		})
	})
}

func inspectorRate(label string, value func() float64, color, muted s.Color) {
	parts := ui.NewMemo(func() [2]string {
		number, unit := rateParts(value())
		return [2]string{number, unit}
	})
	ui.Column().Style(s.Grow(1), s.Gap(7)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.TextColor(muted))
		ui.Row().Style(s.Gap(3), s.Align(s.End)).Children(func() {
			ui.Text(func() string { return parts.Get()[0] }).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(color))
			ui.Text(func() string { return parts.Get()[1] }).Style(s.FontSize(10), s.TextColor(muted), s.Padding(0, 0, 1, 0))
		})
	})
}

func canReannounce(t *session.Task) bool {
	if !t.Run || t.Removing || t.Error != "" || t.Phase == session.PhaseQueued {
		return false
	}
	for _, raw := range t.Source.Trackers {
		u, err := url.Parse(raw)
		if err == nil && u.Host != "" {
			switch u.Scheme {
			case "http", "https", "udp", "udp4", "udp6":
				return true
			}
		}
	}
	return false
}

func (w *mainWindow) connections(id string, p palette, current *ui.Memo[*session.Task]) {
	ui.Text(func() string { return locales.TransferPeerCount(current.Get().Peers) })
	ui.Button(locales.TrackerReannounce()).Disabled(func() bool { return w.app == nil || !canReannounce(current.Get()) }).OnClick(func() {
		w.app.execute(session.Command{Kind: session.CommandReannounce, IDs: []string{id}})
	})
	type connections struct {
		proxy       session.PeerProxyStatus
		trackers    []string
		diagnostics []session.TrackerStatus
		waiting     bool
	}
	details := ui.NewMemoFunc(func() connections {
		t := current.Get()
		return connections{w.snapshot.PeerProxy, t.Trackers, t.Diagnostics, t.Peers == 0}
	}, func(a, b connections) bool {
		return a.proxy == b.proxy && a.waiting == b.waiting && slices.Equal(a.trackers, b.trackers) && slices.Equal(a.diagnostics, b.diagnostics)
	})
	ui.Dynamic(func() {
		state := details.Get()
		proxy := state.proxy
		if !proxy.At.IsZero() {
			ui.Column().Style(s.Gap(4), s.Padding(8, 0)).Children(func() {
				ui.Text(locales.PeerProxyRecentFailure()).Style(s.FontSize(11), s.FontWeight(s.Bold))
				ui.Text(proxy.At.Local().Format("15:04:05")+" · "+peerProxyFailureText(proxy)).Style(s.FontSize(11), s.TextColor(p.orange))
				if proxy.FallbackTried {
					label, color := locales.PeerProxyFallbackConnected(), s.Palette.TextMuted
					if proxy.FallbackFailed != "" {
						label, color = locales.PeerProxyFallbackFailed()+" · "+peerDialCauseText(proxy.FallbackFailed), p.orange
					}
					ui.Text(label).Style(s.FontSize(11), s.TextColor(color))
				}
			})
		}
		ui.Text("Tracker").Style(s.FontWeight(s.Bold))
		if len(state.trackers) == 0 {
			ui.Text(locales.TrackerNoObservations()).Style(s.TextColor(s.Palette.TextMuted))
		}
		for _, tr := range state.trackers {
			ui.Text(tr).Style(s.FontSize(12), s.MaxLines(2))
		}
		for _, tracker := range state.diagnostics {
			state := map[string]string{"waiting": locales.TrackerWaiting(), "announcing": locales.TrackerAnnouncing(), "ok": locales.TrackerSucceeded(), "failed": locales.TrackerFailed()}[tracker.State]
			detail := map[string]string{"timeout": locales.TrackerTimeout(), "dns": locales.TrackerDnsFailed(), "refused": locales.TrackerRefused(), "authorization": locales.TrackerUnauthorized(), "announce": locales.TrackerError()}[tracker.Detail]
			ui.Text(tracker.Host+" · "+state).Style(s.FontSize(11), s.MaxLines(2))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(10), s.TextColor(p.orange))
			}
			if !tracker.Next.IsZero() {
				ui.Text(locales.TrackerNextAnnounce(tracker.Next.Local().Format("15:04:05"))).Style(s.FontSize(10))
			}
		}
		if state.waiting && proxy.At.IsZero() {
			ui.Text(locales.TrackerWaitingHint()).Style(s.FontSize(11))
		}
		ui.Text(locales.TrackerPrivacyHint()).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	})
}

func peerProxyFailureText(status session.PeerProxyStatus) string {
	var label string
	switch status.Failure {
	case session.PeerProxyLookup:
		label = locales.PeerProxyLookup()
	case session.PeerProxyConfig:
		label = locales.PeerProxyConfig()
	case session.PeerProxyConnect:
		label = locales.PeerProxyConnect()
	case session.PeerProxyTLS:
		label = locales.PeerProxyTls()
	case session.PeerProxySOCKS:
		label = locales.PeerProxySocks()
	case session.PeerProxyResponse:
		switch status.Code {
		case 0:
			return locales.PeerProxyResponse()
		case 407:
			return locales.PeerProxyAuthentication()
		default:
			return locales.PeerProxyHttpStatus(status.Code)
		}
	default:
		label = locales.PeerProxyHandshake()
	}
	if status.Cause != "" && status.Cause != session.PeerDialOther {
		label += " · " + peerDialCauseText(status.Cause)
	}
	if status.Failure == session.PeerProxyLookup && status.Code != 0 {
		label += " · " + locales.PeerProxySystemError(status.Code)
	}
	return label
}

func peerDialCauseText(cause session.PeerDialCause) string {
	switch cause {
	case session.PeerDialTimeout:
		return locales.TrackerTimeout()
	case session.PeerDialDNS:
		return locales.TrackerDnsFailed()
	case session.PeerDialRefused:
		return locales.TrackerRefused()
	case session.PeerDialUnreachable:
		return locales.PeerProxyUnreachable()
	default:
		return locales.PeerProxyConnectionFailed()
	}
}
