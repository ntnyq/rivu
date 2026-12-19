package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/problem"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

func TestStructuredErrorUsesCurrentLanguage(t *testing.T) {
	useTestLanguage(t, "zh-Hans")
	issue := problem.Message(problem.Conflict, func(m locales.Messages) string { return m.FilesOwnershipChanged("payload") }, nil)
	before := problemText(issue, "")
	i18n.SetLocaleFunc(func() string { return "en" })
	after := problemText(issue, "")
	if before == after || !strings.Contains(after, "payload") || strings.Contains(after, "文件归属") {
		t.Fatal("error retained previous language", after)
	}
}

func BenchmarkMain1000Tasks(b *testing.B) {
	store, err := config.Open(filepath.Join(b.TempDir(), "settings.json"))
	if err != nil {
		b.Fatal(err)
	}
	w := newWindow(store)
	w.inspector = false
	for i := range 1000 {
		w.snapshot.Tasks = append(w.snapshot.Tasks, session.Task{Record: session.Record{ID: fmt.Sprint(i), Source: session.Source{Name: fmt.Sprintf("Task %d", i)}}})
	}
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestBandwidthUnitsAndInvalidInputs(t *testing.T) {
	for _, value := range []int64{0, 1, 512000, 2000000, 123456789} {
		if got, err := bandwidthValue(value).bytes(); err != nil || got != value {
			t.Fatalf("round trip %d: %d %v", value, got, err)
		}
	}
	for _, value := range []string{"NaN", "+Inf", "-1", "1e30", "abc"} {
		if _, err := parseScaled(value, 1000); err == nil {
			t.Fatal("invalid number", value)
		}
	}
	if got, err := clockMinute("23:59"); err != nil || got != 1439 {
		t.Fatal(got, err)
	}
	if _, err := clockMinute("24:00"); err == nil {
		t.Fatal("invalid time accepted")
	}
}

func TestFileTreeSearchAndDirectoryActions(t *testing.T) {
	useTestLanguage(t, "en")
	files := []session.File{{Path: "a/one", Priority: 1}, {Path: "a/two", Priority: 1}, {Path: "b/three", Priority: 1}}
	var state fileTreeState
	var changes [][]int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			fileTree(files, &state, true, func(indices []int, priority int) {
				if priority != 2 {
					t.Fatalf("priority = %d, want high", priority)
				}
				changes = append(changes, indices)
			}).Style(s.Grow(1), s.MinHeight(0))
		})
	}, 320, 360)
	chooseHigh := func() {
		t.Helper()
		if err := tt.Click("a " + locales.FilesPriorityLabel()); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(locales.FilesPriorityHigh()); err != nil {
			t.Fatal(err)
		}
	}
	chooseHigh()
	if err := tt.Click("a"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("one") || tt.HasText("two") {
		t.Fatal("left arrow did not collapse the selected directory")
	}
	if err := tt.Click(locales.FilesSearch()); err != nil {
		t.Fatal(err)
	}
	tt.Type("two")
	if !tt.HasText("two") || tt.HasText("one") {
		t.Fatal("search did not reveal only the matching child")
	}
	chooseHigh()
	if len(changes) != 2 || !slices.Equal(changes[0], []int{0, 1}) || !slices.Equal(changes[1], []int{1}) {
		t.Fatalf("directory actions selected wrong indices: %v", changes)
	}
	state.search.Set("")
	tt.Frame()
	if tt.HasText("two") {
		t.Fatal("clearing search lost the previous collapsed state")
	}
	if err := tt.Click("a"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("two") {
		t.Fatal("right arrow did not expand the selected directory")
	}
}

func TestFilesInspectorScrollsPastFormerPage(t *testing.T) {
	useTestLanguage(t, "en")
	for _, width := range []int{880, 1180} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
			if err != nil {
				t.Fatal(err)
			}
			w := newWindow(store)
			w.snapshot = fixtureSnapshot()
			task := &w.snapshot.Tasks[0]
			task.Metadata = "fixture.torrent"
			for i := range 200 {
				task.Source.Files = append(task.Source.Files, session.File{Path: fmt.Sprintf("directory/file-%03d", i)})
			}
			w.selectOnly(task.ID)
			w.inspector, w.tab = true, 1
			tt := ui.NewTester(w.view, float32(width), 560)
			tt.Frame()
			if !tt.HasText("file-000") || tt.HasText("file-199") {
				t.Fatal("outline should render visible rows only")
			}
			w.fileState.all.outline.ScrollToEnd()
			w.dispatch(func() { w.snapshot.Tasks[0].DownRate++ })
			tt.Frame()
			tt.Frame()
			if !tt.HasText("file-199") {
				t.Fatal("outline could not scroll to last file")
			}
			if width >= 1060 {
				x := float32(width) - defaultInspectorWidth
				tt.Drag(ui.Point{X: x, Y: 280}, ui.Point{X: x - 82, Y: 280})
				resized := w.inspectorWidth.Peek()
				if resized <= defaultInspectorWidth {
					t.Fatal("divider did not resize inspector")
				}
				for range 2 {
					if err := tt.Click(locales.TransferToggleDetails()); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
				}
				if !tt.HasText("file-199") || w.inspectorWidth.Peek() != resized {
					t.Fatal("collapse lost scroll or width")
				}
			}

		})
	}
}

func TestImportFileOutlineScrollsInsideReview(t *testing.T) {
	useTestLanguage(t, "en")
	var files []session.File
	for i := range 200 {
		files = append(files, session.File{Path: fmt.Sprintf("directory/file-%03d", i)})
	}
	draft := &addWindow{
		windowBase: &windowBase{},
		items:      []importItem{{source: session.Source{Name: "Large torrent", Files: files}}},
	}
	tt := ui.NewTester(draft.view, 550, 660)
	tt.Frame()
	first, ok := tt.Find("file-000")
	if !ok || tt.HasText("file-199") {
		t.Fatal("import should render only visible rows")
	}
	// The first large scroll estimates offscreen row heights. The second
	// reaches the end once the list has measured the rows near it.
	x, y := first.X+10, first.Y+first.H/2
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 10000)
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 500)
	if !tt.HasText("file-199") {
		t.Fatal("scrolling the import outline did not reach the final file")
	}
}

func BenchmarkFileTree10000Files(b *testing.B) {
	paths := make([]string, 10000)
	for i := range paths {
		paths[i] = fmt.Sprintf("folder-%03d/file-%05d", i/100, i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = buildFileOutline(paths, "")
	}
}

func BenchmarkCachedFileTree10000Files(b *testing.B) {
	files := make([]session.File, 10000)
	for i := range files {
		files[i].Path = fmt.Sprintf("folder-%03d/file-%05d", i/100, i)
	}
	state := fileTreeState{}
	state.visible(files)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = state.visible(files)
	}
}
func TestVirtualTaskListReachesLastTask(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.inspector = false
	for i := range 1000 {
		w.snapshot.Tasks = append(w.snapshot.Tasks, session.Task{Record: session.Record{ID: fmt.Sprint(i), Source: session.Source{Name: fmt.Sprintf("Task %d", i)}}})
	}
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	if tt.HasText("Task 999") {
		t.Fatal("offscreen task eagerly built")
	}
	w.listState.ScrollTo(999, s.End)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Task 999") {
		t.Fatal("cannot reach end of virtual list")
	}
}

func TestScheduleAndBandwidthControls(t *testing.T) {
	useTestLanguage(t, "en")
	w := &settingsWindow{windowBase: &windowBase{}, downloadLimit: bandwidthValue(1500), scheduleStart: "23:59"}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			w.bandwidthField("Speed", &w.downloadLimit, false)
			timeField("Start", &w.scheduleStart)
		})
	}, 500, 220)
	tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	if err := tt.Click("23"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	if w.scheduleStart != "00:59" {
		t.Fatalf("time did not wrap at midnight: %s", w.scheduleStart)
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if got, err := w.downloadLimit.bytes(); err != nil || got != 2500 {
		t.Fatalf("stepped bandwidth = %d, %v", got, err)
	}
	if err := tt.Click("Speed " + locales.SettingsBandwidthUnit()); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("MB/s"); err != nil {
		t.Fatal(err)
	}
	if got, err := w.downloadLimit.bytes(); err != nil || got != 2500 || w.downloadLimit.unit != 1000000 {
		t.Fatalf("converted bandwidth = %d, %v", got, err)
	}
}

func TestReannounceAvailability(t *testing.T) {
	task := fixtureSnapshot().Tasks[0]
	for _, tracker := range []string{"https://example.org/announce", "udp://localhost:9000", "http://localhost:9000", "udp4://localhost:7000"} {
		task.Source.Trackers = []string{tracker}
		if !canReannounce(&task) {
			t.Errorf("disabled for %s", tracker)
		}
	}
	task.Phase = session.PhaseQueued
	if canReannounce(&task) {
		t.Fatal("enabled for queued task")
	}
	task.Phase = session.PhaseMetadata
	task.Source.Trackers = []string{"wss://example.org"}
	if canReannounce(&task) {
		t.Fatal("enabled with only websocket trackers")
	}
	task.Source.Trackers = []string{"http://localhost:9000"}
	task.Run = false
	if canReannounce(&task) {
		t.Fatal("enabled for paused task")
	}
}

func TestLiveTagFilterMenu(t *testing.T) {
	useTestLanguage(t, "en")
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	w := newWindow(store)
	w.snapshot = fixtureSnapshot()
	tt := ui.NewTester(w.view, 1180, 760)
	tt.Frame()
	w.dispatch(func() { w.snapshot.Tasks[0].Tags = []string{"images"} })
	tt.Frame()
	if err := tt.Click(locales.TransferFilterTag()); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("images"); err != nil {
		t.Fatal(err)
	}
	if len(w.visible()) != 1 || !tt.HasText(w.snapshot.Tasks[0].Source.Name) {
		t.Fatal("tag filter lost its task")
	}
}
