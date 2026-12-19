package app

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/locales"
)

func TestPlatformWindowDecorations(t *testing.T) {
	for _, goos := range []string{"darwin", "windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			main, settings := mainWindowOptions(goos), settingsWindowOptions(goos)
			if goos == "darwin" {
				if main.TitleBarStyle != mygo.TitleBarHiddenInset || main.TitleBarHeight != 38 || main.TrafficLightPosition == nil || *main.TrafficLightPosition != (mygo.Point{X: 18, Y: 12}) || settings.TitleBarStyle != mygo.TitleBarHiddenInset || settings.TitleBarHeight != 50 {
					t.Fatal("macOS window decoration changed")
				}
			} else {
				for _, opts := range []mygo.WindowOptions{main, settings} {
					if opts.TitleBarStyle != mygo.TitleBarDefault || opts.TitleBarHeight != 0 || opts.TrafficLightPosition != nil {
						t.Fatalf("native controls would overlay application content: %+v", opts)
					}
				}
			}
		})
	}
}

func TestPlatformMenusAndBackgroundPolicy(t *testing.T) {
	useTestLanguage(t, "en")
	app := &application{}
	for _, goos := range []string{"darwin", "windows", "linux"} {
		items := app.menuItems(goos)
		if goos == "darwin" {
			if items[0].Role != mygo.RoleAppMenu || len(items) != 6 {
				t.Fatal("macOS menu changed")
			}
		} else {
			for _, entry := range items[len(items)-1].Submenu {
				if entry.Role == mygo.RoleFront || entry.Role == mygo.RoleZoom && entry.Label != locales.MenuMaximizeRestore() {
					t.Errorf("%s: unexpected window action %q", goos, entry.Label)
				}
			}
			if items[0].Role == mygo.RoleAppMenu {
				t.Fatal("application commands hidden by a macOS-only menu")
			}
			for _, label := range []string{locales.MenuSettings(), locales.MenuQuit(), locales.MenuAbout()} {
				found := false
				for _, item := range items[0].Submenu {
					if item.Label == label && item.Role == "" && item.Click != nil {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: %s has no visible action", goos, label)
				}
			}
		}
		if !canRunInBackground(goos, true) {
			t.Errorf("%s cannot restore from working tray", goos)
		}
		if canRunInBackground(goos, false) != (goos == "darwin") {
			t.Errorf("%s can become unreachable without a tray", goos)
		}
		want := "Ctrl+,"
		if goos == "darwin" {
			want = "⌘,"
		}
		if shortcutHint(goos, ",") != want {
			t.Errorf("%s settings shortcut", goos)
		}
	}
}

func TestNativeTitleBarContentBounds(t *testing.T) {
	for _, code := range []string{"zh-Hans", "zh-Hant", "en", "ja", "ko"} {
		t.Run(code, func(t *testing.T) {
			useTestLanguage(t, code)
			store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, width := range []int{880, 1180} {
				for _, collapsed := range []bool{false, true} {
					w := newWindow(store)
					w.snapshot = fixtureSnapshot()
					w.sidebarHidden = collapsed
					tt := ui.NewTester(w.view, float32(width), 560)
					// Default native decorations live outside the content area, on either side.
					tt.SetTitleBar(ui.TitleBar{})
					tt.Frame()
					for _, label := range []string{locales.TransferAdd(), locales.TransferSearch(), locales.TransferToggleDetails()} {
						bounds, ok := tt.Find(label)
						if !ok || bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > float32(width) || bounds.Y+bounds.H > 69 {
							t.Errorf("%s %d collapsed=%v: toolbar control clipped: %s %+v", code, width, collapsed, label, bounds)
						}
					}
					if !collapsed {
						bounds, ok := tt.Find(locales.SidebarCollapse())
						if !ok || bounds.Y+bounds.H > 69 {
							t.Errorf("sidebar kept an extra titlebar row: %+v", bounds)
						}
					}
				}
			}
		})
	}
}

func TestDesktopTransferActions(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	tt := ui.NewTester(w.view, 1180, 760)
	name := w.snapshot.Tasks[0].Source.Name
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	if got := w.ids(); !slices.Equal(got, []string{"1"}) {
		t.Fatalf("selection: %v", got)
	}
	if err := tt.RightClick(name); err != nil {
		t.Fatal(err)
	}
	label := locales.FilesReveal(runtime.GOOS)
	if !slices.Contains(tt.Menu(), label) {
		t.Fatalf("missing %q in %v", label, tt.Menu())
	}
	tt.CloseMenu()
	if err := tt.Click(locales.TransferToggleDetails()); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find(label); !ok {
		t.Fatalf("missing inspector action %q", label)
	}
	if err := tt.Click(locales.TransferRemoveSelected()); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find(locales.RemovalTrashFiles(locales.FilesTrashName(runtime.GOOS))); !ok {
		t.Error("missing removal option")
	}
	tt.Key(0, ui.KeyEscape)
	if w.removeOpen.Get() {
		t.Error("removal dialog did not close")
	}
}

func TestDesktopSettings(t *testing.T) {
	for _, code := range locales.Catalog.Languages() {
		t.Run(code, func(t *testing.T) {
			useTestLanguage(t, code)
			store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, goos := range []string{"darwin", "windows", "linux"} {
				w := newSettingsWindow(store)
				w.settings.Tray = false
				w.settings.Login = true
				w.settings.BackgroundLogin = false
				tt := ui.NewTester(func() { w.settingsViewFor(goos) }, 640, 520)
				tt.Frame()
				if _, ok := tt.Find(locales.SettingsTray(goos)); !ok || !tt.HasText(locales.SettingsTrayHint(goos)) || !tt.HasText(locales.SettingsBackgroundHint(goos)) {
					t.Errorf("%s: missing tray settings", goos)
				}
				if err := tt.Click(locales.SettingsLoginBackground()); err != nil {
					t.Fatal(err)
				}
				if w.settings.BackgroundLogin != (goos == "darwin") {
					t.Errorf("%s: background login without tray = %t", goos, w.settings.BackgroundLogin)
				}
				if err := tt.Click(locales.SettingsTray(goos)); err != nil {
					t.Fatal(err)
				}
				if !w.settings.Tray {
					t.Errorf("%s: tray preference did not change", goos)
				}
				if goos != "darwin" {
					if err := tt.Click(locales.SettingsLoginBackground()); err != nil {
						t.Fatal(err)
					}
					if !w.settings.BackgroundLogin {
						t.Errorf("%s: background login unavailable with tray enabled", goos)
					}
				}
				if err := tt.Click(locales.SettingsNotifications()); err != nil {
					t.Fatal(err)
				}
				if !tt.HasText(locales.SettingsNotificationsHint(goos)) {
					t.Errorf("%s: missing notification settings", goos)
				}
			}
		})
	}
}

func TestDesktopSearchSurvivesSnapshot(t *testing.T) {
	useTestLanguage(t, "en")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	tt := ui.NewTester(w.view, 1180, 760)
	if err := tt.Click(locales.TransferSearch()); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ub")
	w.dispatch(func() { w.snapshot.Tasks[0].Done = 0 })
	tt.Frame()
	tt.Type("untu")
	if w.search.Get() != "Ubuntu" || !tt.Focused(locales.TransferSearch()) || !tt.HasText(taskPercent(w.snapshot.Tasks[0])) || tt.HasText(w.snapshot.Tasks[1].Source.Name) {
		t.Errorf("snapshot lost search or current progress, search=%q", w.search.Get())
	}
}

func TestDesktopSelectionAndRemovalConsent(t *testing.T) {
	useTestLanguage(t, "en")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	clickRow := func(index int, mods ui.Modifiers) {
		t.Helper()
		name := w.snapshot.Tasks[index].Source.Name
		bounds, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing task %q", name)
		}
		point := ui.Point{X: bounds.X + 5, Y: bounds.Y + 5}
		tt.Press(point, mods)
		tt.Release(point)
		tt.Frame()
	}
	clickRow(0, 0)
	clickRow(2, ui.Shift)
	if got := w.ids(); !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Fatalf("range selection = %v", got)
	}
	clickRow(1, ui.Cmd)
	if got := w.ids(); !slices.Equal(got, []string{"1", "3"}) {
		t.Fatalf("selection after toggling the middle row = %v", got)
	}

	trash := locales.RemovalTrashFiles(locales.FilesTrashName(runtime.GOOS))
	for range 2 {
		if err := tt.Click(locales.TransferRemoveSelected()); err != nil {
			t.Fatal(err)
		}
		if tt.Checked(trash) {
			t.Fatal("file removal must require consent each time the dialog opens")
		}
		if err := tt.Click(trash); err != nil {
			t.Fatal(err)
		}
		w.dispatch(func() { w.snapshot.Tasks[0].DownRate++ })
		tt.Frame()
		if !tt.Checked(trash) {
			t.Fatal("transfer update reset the open dialog")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
}

func TestSnapshotUpdatesRetainNodes(t *testing.T) {
	useTestLanguage(t, "en")
	for tab, mode := range []string{"overview", "files", "connections", "collapsed"} {
		t.Run(mode, func(t *testing.T) {
			store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
			if err != nil {
				t.Fatal(err)
			}
			w := newWindow(store)
			w.snapshot = fixtureSnapshot()
			w.selectOnly("1")
			w.inspector = mode != "collapsed"
			if w.inspector {
				w.tab = tab
			}
			tt := ui.NewTester(w.view, 1180, 760)
			tt.Frame()
			tt.Frame()
			for _, change := range []string{"same", "speed", "progress", "file"} {
				next := fixtureSnapshot()
				task := &next.Tasks[0]
				if change != "same" {
					task.DownRate += 1000000
					task.UpRate += 200000
					next.DownRate += 1000000
					next.UpRate += 200000
				}
				if change == "progress" || change == "file" {
					task.Done += 1000000000
				}
				if change == "file" {
					task.Files[0].Done += 1000000
				}
				before, n := tt.Stats(), len(tt.Remakes())
				w.dispatch(func() { w.snapshot = next })
				tt.Frame()
				if made := tt.Stats().Made - before.Made; made != 0 {
					t.Errorf("%s created %d nodes: %+v", change, made, tt.Remakes()[n:])
				}
				if !tt.HasText(taskPercent(*task)) || !tt.HasText("↓ "+rate(task.DownRate)+"   ↑ "+rate(task.UpRate)) || !tt.HasText(eta(*task)) {
					t.Errorf("%s did not update task row", change)
				}
				if mode == "overview" {
					number, _ := rateParts(task.DownRate)
					if !tt.HasExactText(number) {
						t.Errorf("%s did not update inspector speed %q", change, number)
					}
				}
			}
			if reads, writes := tt.Untracked(), tt.OwnedWrites(); len(reads) != 0 || len(writes) != 0 {
				t.Errorf("untracked reads %v, writes during render %v", reads, writes)
			}
		})
	}
}

func TestSearchEscapeAndTagCompletion(t *testing.T) {
	useTestLanguage(t, "en")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	tt := ui.NewTester(w.view, 1180, 760)
	if err := tt.Click(locales.TransferSearch()); err != nil {
		t.Fatal(err)
	}
	tt.Type("ubu")
	tt.Key(0, ui.KeyEscape)
	if w.search.Peek() != "" || !tt.HasText(w.snapshot.Tasks[1].Source.Name) {
		t.Fatal("Escape did not clear search")
	}
	var draft tagDraft
	editor := ui.NewTester(func() {
		ui.Column().Children(func() {
			draft.field([]string{"linux"}, func() []string { return []string{"linux", "archives", "images"} })
		})
	}, 360, 240)
	if err := editor.Click(locales.TransferTags()); err != nil {
		t.Fatal(err)
	}
	editor.Type("arc")
	if !editor.HasText("archives") || editor.HasText("images") {
		t.Fatal("unfiltered tag suggestions")
	}
	editor.Key(0, ui.KeyDown)
	editor.Key(0, ui.KeyEnter)
	editor.Type("images")
	if got := draft.values(); !slices.Equal(got, []string{"linux", "archives", "images"}) {
		t.Fatalf("saved tags %q", got)
	}
	editor.Key(0, ui.KeyEnter)
	editor.Key(0, ui.KeyBackspace)
	if got := draft.values(); !slices.Equal(got, []string{"linux", "archives"}) {
		t.Fatalf("removed tags %q", got)
	}
}

// BenchmarkSnapshotRefresh isolates rendering from the session's snapshot copy.
func BenchmarkSnapshotRefresh(b *testing.B) {
	for _, mode := range []string{"list", "overview", "files"} {
		b.Run(mode, func(b *testing.B) {
			store, err := config.Open(filepath.Join(b.TempDir(), "settings.json"))
			if err != nil {
				b.Fatal(err)
			}
			w := newWindow(store)
			first, second := fixtureSnapshot(), fixtureSnapshot()
			second.Tasks[0].DownRate += 1000000
			second.DownRate += 1000000
			w.snapshot = first
			w.selectOnly("1")
			w.inspector = mode != "list"
			if mode == "files" {
				w.tab = 1
			}
			tt := ui.NewTester(w.view, 1180, 760)
			tt.Frame()
			tt.Frame()
			before := tt.Stats().Made
			b.ReportAllocs()
			for b.Loop() {
				w.dispatch(func() {
					if w.snapshot.DownRate == first.DownRate {
						w.snapshot = second
					} else {
						w.snapshot = first
					}
				})
				tt.Frame()
			}
			b.ReportMetric(float64(tt.Stats().Made-before)/float64(b.N), "nodes/op")
		})
	}
}
