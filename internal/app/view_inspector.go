package app

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

// Keep the editor, scroll position and file tree mounted across speed updates.
func (w *mainWindow) inspectorView() {
	type selection struct {
		id  string
		tab int
	}
	ui.DynamicOn(func() selection {
		w.observe()
		if task := w.chosen(); task != nil {
			return selection{task.ID, w.tab}
		}
		return selection{}
	}, func(_ selection) { w.renderInspector() })
}

func (w *mainWindow) renderInspector() {
	p := designTheme()

	ui.Column().Style(s.Width(271), s.NoShrink(true), s.Height(s.Fill), s.Padding(22, 18), s.Gap(0), s.Background(p.alt), s.BorderColor(p.line), s.BorderWidth(0, 0, 0, 1)).Children(func() {
		t := w.chosen()
		if t == nil {
			ui.Text(locales.TransferDetails()).Style(s.FontSize(14), s.FontWeight(600))
			ui.Text(locales.TransferSelectHint()).Style(s.FontSize(11), s.TextColor(p.muted), s.Padding(20, 0))
			return
		}
		ui.Dynamic(func() {
			w.observe()
			t := w.chosen()
			if t == nil {
				return
			}
			ui.Row().Style(s.Height(48)).Children(func() {
				fileSymbol(*t, true)
				ui.Spacer()
				ui.Text(phaseLabel(t.Phase)).Style(s.FontSize(10), s.TextColor(taskColor(t.Phase)), s.Padding(4, 7), s.Radius(5), s.Background(p.soft))
			})
			ui.Text(t.Source.Name).Style(s.FontSize(14), s.FontWeight(600), s.MaxLines(3), s.Padding(17, 0, 6, 0))
			subtitle := locales.TransferFileSummary(bytes(t.TotalSize))
			if t.Metadata == "" {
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
				w.observe()
				if current := w.chosen(); current != nil && current.Metadata != "" {
					return current.Source.Files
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
					w.app.execute(session.Command{Kind: session.CommandPriority, IDs: []string{t.ID}, FileIndices: indices, Priority: priority})
				}).Style(s.Grow(1), s.Shrink(1), s.MinHeight(0))
			})
			return
		}

		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(0)).Children(func() {
				switch w.tab {
				case 0:
					ui.Dynamic(func() {
						w.observe()
						t := w.chosen()
						if t == nil {
							return
						}
						ui.Text(locales.TransferProgress()).Style(s.FontSize(10), s.TextColor(p.muted))
						ui.Row().Style(s.Gap(2), s.Align(s.End), s.Padding(8, 0, 9, 0)).Children(func() {
							ui.Textf("%.1f", progress(*t)*100).Style(s.FontSize(26), s.FontWeight(600))
							ui.Text("%").Style(s.FontSize(13), s.TextColor(p.muted))
						})
						progressTrack(progress(*t), taskColor(t.Phase), p.track, 4)
						ui.Text(bytes(t.Done)+" / "+bytes(t.Size)).Style(s.FontSize(10), s.TextColor(p.muted), s.Padding(9, 0, 0, 0))
						ui.Row().Style(s.Gap(20), s.Padding(22, 0, 18, 0)).Children(func() {
							for i, v := range []struct {
								label string
								value float64
							}{{locales.TransferDownloadSpeed(), t.DownRate}, {locales.TransferUploadSpeed(), t.UpRate}} {
								ui.Column().Style(s.Grow(1), s.Gap(7)).Children(func() {
									ui.Text(v.label).Style(s.FontSize(10), s.TextColor(p.muted))
									number, unit := rateParts(v.value)
									color := p.text
									if i == 0 {
										color = p.blue
									}
									ui.Row().Style(s.Gap(3), s.Align(s.End)).Children(func() {
										ui.Text(number).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(color))
										ui.Text(unit).Style(s.FontSize(10), s.TextColor(p.muted), s.Padding(0, 0, 1, 0))
									})
								})
							}
						})
						ui.Column().Style(s.Padding(14, 0, 0, 0), s.BorderColor(p.line), s.Gap(12), s.BorderWidth(1, 0, 0, 0)).Children(func() {
							for _, v := range [][2]string{{locales.TransferTimeRemaining(), eta(*t)}, {locales.TransferUploaded(), bytes(t.Uploaded)}, {locales.TransferShareRatio(), fmt.Sprintf("%.2f", float64(t.Uploaded)/float64(max(1, t.TotalSize)))}, {locales.TransferConnectedPeers(), fmt.Sprint(t.Peers)}, {locales.TransferDateAdded(), t.Added.Format("01-02 15:04")}} {
								ui.Row().Style(s.Gap(8)).Children(func() {
									ui.Text(v[0]).Style(s.FontSize(10), s.TextColor(p.muted))
									ui.Spacer()
									ui.Text(v[1]).Style(s.FontSize(10))
								})
							}
						})
						ui.Column().Style(s.Margin(17, 0, 0, 0), s.Padding(17, 0, 0, 0), s.BorderColor(p.line), s.Gap(10), s.BorderWidth(1, 0, 0, 0)).Children(func() {
							ui.Text(locales.FilesSaveLocation()).Style(s.FontSize(10), s.TextColor(p.muted))
							loc := ui.Row().Style(s.Gap(7)).Focusable().Label(locales.FilesReveal(runtime.GOOS))
							loc.Children(func() {
								glyph("folder", 15, p.blue)
								ui.Text(compactPath(t.Destination)).Style(s.FontSize(10), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).TruncateStart().
									Tooltip(t.Destination)
								glyph("external", 15, p.blue)
							})
							loc.OnClick(func() {
								w.reveal(t.Destination)
							})
						})
						seed := locales.SeedingKeep()
						if t.SeedRatio == 0 {
							seed = locales.SeedingStopAfterDownload()
						}
						note := locales.SeedingForever()
						if t.SeedRatio == 0 {
							note = ""
						}
						if t.SeedRatio > 0 {
							note = locales.SeedingRatioGoal(t.SeedRatio)
						}
						ui.Text(seed+"\n"+note).Style(s.FontSize(10), s.TextColor(p.muted), s.Padding(18, 0, 0, 0))
						change := actionButton("settings", locales.SeedingPolicy(), false).Style(s.FontSize(10), s.TextColor(p.blue), s.Margin(10, 0)).Disabled(w.app == nil)
						change.Menu(func(m *ui.Menu) {
							for _, v := range []struct {
								label string
								ratio float64
							}{{locales.SeedingStopOnCompletion(), 0}, {locales.SeedingRatioTwo(), 2}, {locales.SeedingForever(), -1}} {
								m.Item(v.label).OnClick(func() {
									w.app.execute(session.Command{Kind: session.CommandSeedRatio, IDs: []string{t.ID}, Ratio: v.ratio})
								})
							}
						})
						ui.Text(locales.SeedingElapsed(float64(t.SeedSeconds)/3600)).Style(s.FontSize(10), s.TextColor(p.muted))
						durationLabel := locales.SeedingUnlimitedDuration()
						if t.SeedLimitSeconds > 0 {
							durationLabel = locales.SeedingDurationLimit(float64(t.SeedLimitSeconds) / 3600)
						}
						menuControl(locales.SeedingDuration(), durationLabel).Disabled(w.app == nil).Menu(func(m *ui.Menu) {
							for _, hours := range []int64{0, 1, 24, 72} {
								label := locales.SeedingUnlimitedDuration()
								if hours > 0 {
									label = locales.SeedingDurationLimit(float64(hours))
								}
								m.Item(label).Checked(t.SeedLimitSeconds == hours*3600).OnClick(func() {
									w.app.execute(session.Command{Kind: session.CommandSeedDuration, IDs: []string{t.ID}, SeedLimitSeconds: hours * 3600})
								})
							}
						})
					})
					if w.tagsTask != t.ID {
						w.tagsTask = t.ID
						w.tagsDraft = strings.Join(t.Tags, ", ")
					}
					field(locales.TransferTags(), &w.tagsDraft)
					ui.Button(locales.TransferSaveTags()).Disabled(w.app == nil).OnClick(func() {
						w.app.execute(session.Command{Kind: session.CommandTags, IDs: []string{t.ID}, Tags: parseTags(w.tagsDraft)})
					})
					ui.Dynamic(func() {
						w.observe()
						t := w.chosen()
						if t == nil {
							return
						}
						ui.Button(locales.TransferChangeLocation()).Disabled(w.app == nil || t.Metadata == "").OnClick(func() {
							w.chooseRelocation(t.ID)
						})
						if t.Error != "" {
							ui.Text(taskError(*t)).Style(s.FontSize(11), s.TextColor(p.orange), s.Padding(12), s.Radius(7), s.Background(p.orange.Alpha(.09)))
							ui.Button(locales.TransferRetry()).Disabled(w.app == nil).OnClick(func() {
								w.app.execute(session.Command{Kind: session.CommandResume, IDs: []string{t.ID}})
							})
						}

					})
				case 2:
					ui.Dynamic(func() {
						w.observe()
						t := w.chosen()
						if t == nil {
							return
						}
						ui.Text(locales.TransferPeerCount(t.Peers))
						proxy := w.snapshot.PeerProxy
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
						if len(t.Trackers) == 0 {
							ui.Text(locales.TrackerNoObservations()).Style(s.TextColor(s.Palette.TextMuted))
						}
						for _, tr := range t.Trackers {
							ui.Text(tr).Style(s.FontSize(12), s.MaxLines(2))
						}
						for _, tracker := range t.Diagnostics {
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
						if t.Peers == 0 && proxy.At.IsZero() {
							ui.Text(locales.TrackerWaitingHint()).Style(s.FontSize(11))
						}
						ui.Text(locales.TrackerPrivacyHint()).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					})
				}
			})
		})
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
