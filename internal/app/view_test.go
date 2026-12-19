package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func fixtureSnapshot() session.Snapshot {
	now := time.Date(2026, 10, 12, 10, 24, 0, 0, time.Local)
	tasks := []session.Task{
		{Record: session.Record{ID: "1", Source: session.Source{Name: "Ubuntu 24.04.1 Desktop"}, Run: true, Uploaded: 1550000000}, Phase: "downloading", Size: 5900000000, Done: 3680000000, DownRate: 8400000, UpRate: 420000, Peers: 24},
		{Record: session.Record{ID: "2", Source: session.Source{Name: "Blender Open Movies"}, Run: true, Uploaded: 320000000}, Phase: "downloading", Size: 12400000000, Done: 4740000000, DownRate: 4200000, UpRate: 330000, Peers: 18},
		{Record: session.Record{ID: "3", Source: session.Source{Name: "Debian 12.7.0 arm64"}, Run: true, Completed: true, Uploaded: 806000000}, Phase: "seeding", Size: 650000000, Done: 650000000, UpRate: 450000, Peers: 8},
		{Record: session.Record{ID: "4", Source: session.Source{Name: "Sintel · Open Movie"}, Completed: true, Uploaded: 2560000000}, Phase: "completed", Size: 1280000000, Done: 1280000000},
		{Record: session.Record{ID: "5", Source: session.Source{Name: "LibreOffice 24.8 Archive"}}, Phase: "paused", Size: 980000000, Done: 212000000},
		{Record: session.Record{ID: "6", Source: session.Source{Name: "Fedora Workstation 40"}, Run: true}, Phase: "error", Size: 2140000000, Done: 317000000, Error: "下载磁盘空间不足"},
	}
	for i := range tasks {
		t := &tasks[i]
		t.TotalSize = t.Size
		t.Metadata = "fixture"
		t.SeedRatio = 2
		t.Destination = "/Users/demo/Downloads/Rivu"
		t.Added = now.Add(-time.Duration(i+1) * time.Hour)
		t.Source.Files = []session.File{{Path: t.Source.Name, Size: t.Size, Priority: 1}}
		t.Files = []session.File{{Path: t.Source.Name, Size: t.Size, Done: t.Done, Priority: 1}}
	}
	return session.Snapshot{DownRate: 12600000, UpRate: 1200000, Tasks: tasks}
}
func TestFilterSelectionAndEmptyState(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	s, _ := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	w := newWindow(s)
	w.snapshot = fixtureSnapshot()
	w.diskFree = 128000000000
	w.diskTotal = 512000000000
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	if err := tt.Click("已暂停"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if w.filter != 4 || len(w.visible()) != 1 {
		t.Fatal("filter failed")
	}
	w.search.Set("not found")
	tt.Frame()
	if !tt.HasText("没有匹配的任务") {
		t.Fatal("missing empty state")
	}
	w.search.Set("")
	w.selectOnly("3")
	if len(w.ids()) != 1 {
		t.Fatal("selection failed")
	}
}

func TestStatusBarAnnouncesChanges(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	tt.UseScreenReader()

	w.report("Transfer paused", nil)
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{w.status}) {
		t.Fatalf("announcements = %q, want %q", got, w.status)
	}
	w.snapshot.DownRate = 120000
	w.refresh()
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("speed change repeated the announcement: %q", got)
	}
}

func TestDroppedFilesJoinPendingFIFO(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	f := newAddQueueFixture()
	w := newWindow(store)
	w.app = f.a
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	f.a.receive([]string{"B.torrent"}) // Deferred delivery is waiting for its UI turn.
	if !tt.DropFiles(ui.Point{X: 250, Y: 100}, "C.torrent", "D.torrent") {
		t.Fatal("main view did not accept the dropped files")
	}
	tt.Frame()
	tt.Frame() // Further frames must not deliver the same drop again.
	want := []string{"B.torrent", "C.torrent", "D.torrent"}
	if len(f.batches) != 0 || len(f.posted) != 1 || !slices.Equal(f.a.pending, want) {
		t.Fatalf("drop bypassed deferred FIFO: shown=%v pending=%v posts=%d", f.batches, f.a.pending, len(f.posted))
	}
	f.drain()
	if len(f.batches) != 1 || !slices.Equal(f.batches[0], want) {
		t.Fatalf("drop was lost or reordered: %v", f.batches)
	}
	f.drain()
	if len(f.batches) != 1 {
		t.Fatal("drop delivered more than once")
	}
}

func TestDetailsRequireSelection(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{880, 1180} {
		w := newWindow(store)
		tt := ui.NewTester(w.view, float32(width), 760)
		tt.Frame()
		if w.inspector || tt.HasText(locales.TransferSelectHint()) {
			t.Fatal("details opened without a selection")
		}
		if err := tt.Click(locales.TransferToggleDetails()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if w.inspector {
			t.Fatal("empty library allowed details to open")
		}
		w.snapshot = fixtureSnapshot()
		w.selectOnly("1")
		w.refresh()
		tt.Frame()
		if tt.HasText(locales.TransferOverview()) {
			t.Fatal("selection opened details before they were requested")
		}
		if err := tt.Click(locales.TransferToggleDetails()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText(locales.TransferOverview()) {
			t.Fatal("selected task details did not open")
		}
		w.snapshot = session.Snapshot{}
		w.refresh()
		tt.Frame()
		if tt.HasText(locales.TransferOverview()) || tt.HasText(locales.TransferSelectHint()) {
			t.Fatal("details remained visible after the selected task was removed")
		}
	}
}

func TestConnectionsShowsPeerProxyFailure(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	w.selectOnly("1")
	w.inspector, w.tab = true, 2
	w.snapshot.PeerProxy = session.PeerProxyStatus{
		At:      time.Date(2026, 11, 22, 1, 2, 3, 0, time.Local),
		Failure: session.PeerProxyResponse, Code: 403,
		FallbackTried: true, FallbackFailed: session.PeerDialTimeout,
	}
	tester := ui.NewTester(w.view, 880, 760)
	tester.Frame()
	for _, label := range []string{
		"最近一次节点代理失败（所有任务）",
		"01:02:03 · 代理拒绝 CONNECT（HTTP 403）",
		"通过系统网络连接失败 · 连接超时",
	} {
		if !tester.HasText(label) {
			t.Errorf("missing connection diagnostic %q", label)
		}
	}
	w.snapshot.PeerProxy.FallbackFailed = ""
	w.refresh()
	tester.Frame()
	if !tester.HasText("已通过系统网络建立连接") {
		t.Fatal("missing successful system route")
	}
}

func TestViewSnapshots(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	s, _ := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	for _, dark := range []bool{false, true} {
		for _, size := range [][2]int{{1280, 818}, {1180, 760}, {880, 560}} {
			for _, state := range []string{"tasks", "empty", "collapsed", "fullscreen"} {
				w := newWindow(s)
				w.snapshot = fixtureSnapshot()
				w.diskFree = 128000000000
				w.diskTotal = 512000000000
				w.selectOnly("1")
				w.inspector = state == "tasks"
				if state != "tasks" {
					w.snapshot = session.Snapshot{}
					w.sidebarHidden = state == "collapsed"
				}
				if size[0] < 1060 {
					w.inspector = false
				}
				tt := ui.NewTester(w.view, float32(size[0]), float32(size[1]))
				if state != "fullscreen" {
					tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 104})
				}
				tt.SetDark(dark)
				tt.Frame()
				if !tt.HasText("全部任务") {
					t.Fatal("missing task screen")
				}
				if dir := os.Getenv("RIVU_SNAPSHOTS"); dir != "" {
					_ = os.MkdirAll(dir, 0o755)
					theme := "light"
					if dark {
						theme = "dark"
					}
					prefix := ""
					if state != "tasks" {
						prefix = state + "-"
					}
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s%s-%d.png", prefix, theme, size[0])))
					if err != nil {
						t.Fatal(err)
					}
					if err = png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
					f.Close()
				}
			}
		}
	}
}
func TestPresentation(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	s := fixtureSnapshot()
	if !matches(s.Tasks[2], 3) || matches(s.Tasks[4], 1) {
		t.Fatal("incorrect overlapping counts")
	}
	if progress(s.Tasks[0]) <= 0 || eta(s.Tasks[4]) != "—" {
		t.Fatal("invalid progress")
	}
}

func TestAuxiliaryViewSnapshots(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	store, _ := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	settings := newSettingsWindow(store)
	app := &application{store: store, snapshot: fixtureSnapshot()}
	emptyApp := &application{store: store}
	add := &addWindow{windowBase: &windowBase{}, settings: store.Snapshot(), destination: store.Snapshot().Destination, start: true, input: "Ubuntu 24.04.1 Desktop.torrent", preparedInput: "Ubuntu 24.04.1 Desktop.torrent", free: 128000000000, items: []importItem{{source: session.Source{Name: "Ubuntu 24.04.1 Desktop", Files: []session.File{{Path: "ubuntu-24.04.1-desktop-arm64.iso", Size: 5900000000, Priority: 1}}}}}}
	for _, dark := range []bool{false, true} {
		for _, v := range []struct {
			name          string
			view          func()
			width, height int
		}{
			{"settings-general", func() { settings.settingsTab = 0; settings.settingsView() }, 750, 630},
			{"settings-updates", func() { settings.settingsTab = 4; settings.settingsView() }, 750, 630},
			{"settings-downloads", func() { settings.settingsTab = 1; settings.settingsView() }, 750, 630},
			{"settings-automation", func() { settings.settingsTab = 5; settings.settingsView() }, 750, 630},
			{"add-download", add.view, 550, 660},
			{"menu-bar", app.trayView, trayWidth, presentTray(app.snapshot).height()},
			{"menu-bar-empty", emptyApp.trayView, trayWidth, presentTray(emptyApp.snapshot).height()},
			{"menu-bar-material", func() { app.trayView() }, trayWidth, presentTray(app.snapshot).height()},
		} {
			tt := ui.NewTester(v.view, float32(v.width), float32(v.height))
			tt.SetDark(dark)
			if v.name == "menu-bar-material" {
				tt.SetVibrancy(true)
			}
			tt.Frame()
			if dir := os.Getenv("RIVU_SNAPSHOTS"); dir != "" {
				theme := "light"
				if dark {
					theme = "dark"
				}
				f, err := os.Create(filepath.Join(dir, v.name+"-"+theme+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err = png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
				f.Close()
			}
		}
	}
}

// Cover the native-material path too: a software-only opaque snapshot previously
// hid the fully transparent background that appeared in the macOS popover.
func TestTrayLayoutAndMaterial(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	store, _ := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	app := &application{store: store, snapshot: fixtureSnapshot()}
	for _, dark := range []bool{false, true} {
		for _, snapshot := range []session.Snapshot{fixtureSnapshot(), {}, {Tasks: fixtureSnapshot().Tasks[5:]}} {
			app.snapshot = snapshot
			preview := presentTray(snapshot)
			tt := ui.NewTester(app.trayView, trayWidth, float32(preview.height()))
			tt.SetDark(dark)
			tt.SetVibrancy(true)
			if alpha := tt.Image().RGBAAt(4, 40).A; alpha < 240 {
				t.Fatalf("popover material has insufficient tint: alpha=%d", alpha)
			}
			for _, label := range []string{"打开主窗口", "添加下载", "设置", "限速模式"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > trayWidth || r.Y+r.H > float32(preview.height()) {
					t.Fatalf("%s clipped or missing at height %d: %+v", label, preview.height(), r)
				}
			}
			if len(snapshot.Tasks) == 6 {
				if !tt.HasText("LibreOffice 24.8 Archive") || !tt.HasText("8.4 MB/s") || !tt.HasText("1 个任务需要处理") {
					t.Fatal("missing paused preview, transfer rate, or attention link")
				}
				if tt.HasText("Sintel") || tt.HasText("Fedora") {
					t.Fatal("completed or error task included in preview")
				}
			}
		}
	}
}
