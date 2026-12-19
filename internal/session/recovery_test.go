package session

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/files"
)

type observedEngine struct {
	fakeEngine
	observation Observation
	peak        int
}

func (e *observedEngine) Attach(r Record) error {
	if err := e.fakeEngine.Attach(r); err != nil {
		return err
	}
	e.peak = max(e.peak, len(e.running))
	return nil
}
func (e *observedEngine) Observe(string) Observation { return e.observation }
func observedManager(t *testing.T, o Observation) *Manager {
	m, _ := manager(t)
	m.cancel()
	<-m.done
	m.engine = &observedEngine{fakeEngine: fakeEngine{running: map[string]bool{}}, observation: o}
	return m
}
func addPayload(t *testing.T, m *Manager, name string) string {
	t.Helper()
	id, err := m.Import(context.Background(), Import{Source: Source{Name: name, Identity: Identity{V1: name}, Meta: []byte("fixture"), Files: []File{{Path: name, Size: 10, Priority: 1}}}, Destination: t.TempDir(), Run: true, SeedRatio: 2})
	if err != nil {
		t.Fatal(err)
	}
	return id
}
func TestMetadataQueueYields(t *testing.T) {
	m := observedManager(t, Observation{Phase: "metadata"})
	a := add(t, m, "a", true)
	b := add(t, m, "b", true)
	c := add(t, m, "c", true)
	for _, id := range []string{a, b} {
		s := m.samples[id]
		s.since = time.Now().Add(-10 * time.Minute)
		m.samples[id] = s
	}
	m.tick()
	if !m.active[c] {
		t.Fatal("third magnet remains queued behind two metadata tasks stalled for ten minutes")
	}
}
func TestConnectedStallYields(t *testing.T) {
	m := observedManager(t, Observation{Phase: "downloading", Peers: 1})
	m.settings.Concurrent = 1
	a := addPayload(t, m, "a")
	b := addPayload(t, m, "b")
	s := m.samples[a]
	s.since = time.Now().Add(-10 * time.Minute)
	m.samples[a] = s
	m.tick()
	if !m.active[b] {
		t.Fatal("queued payload starves while first task has a peer but receives zero bytes")
	}
}
func TestMaintenanceReleaseHonorsLoadError(t *testing.T) {
	m := observedManager(t, Observation{Phase: "metadata"})
	a := add(t, m, "a", true)
	release, err := m.Quiesce()
	if err != nil {
		t.Fatal(err)
	}
	m.loadErr = errors.New("uncertain commit requires reload")
	m.barrier = true
	release()
	if m.active[a] || !m.barrier {
		t.Fatal("release bypassed persistence recovery barrier")
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if !m.active[a] {
		t.Fatal("explicit reload did not restore admission")
	}
}

func TestReloadRetainsMaintenanceBarrier(t *testing.T) {
	m := observedManager(t, Observation{Phase: PhaseMetadata})
	id := add(t, m, "maintenance", true)
	release, err := m.Quiesce()
	defer release()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if !m.Snapshot().Quiesced || m.active[id] {
		t.Fatal("reload released another operation's maintenance hold")
	}
	release()
	if m.Snapshot().Quiesced || !m.active[id] {
		t.Fatal("last maintenance release did not restore admission")
	}
}

func TestMaintenanceHoldsReleaseIndependently(t *testing.T) {
	for _, reload := range []bool{false, true} {
		t.Run(fmt.Sprintf("reload=%t", reload), func(t *testing.T) {
			m := observedManager(t, Observation{Phase: PhaseMetadata})
			id := add(t, m, "held", true)
			update, err := m.Quiesce()
			if err != nil {
				t.Fatal(err)
			}
			defer update()
			sleep, err := m.Quiesce()
			if err != nil {
				t.Fatal(err)
			}
			defer sleep()
			if reload {
				if err := m.Reload(); err != nil {
					t.Fatal(err)
				}
			}
			sleep()
			sleep() // A duplicate OS callback must not release the update's hold.
			if !m.Snapshot().Quiesced || m.active[id] {
				t.Fatal("waking released the update's maintenance hold")
			}
			if err := m.Execute(t.Context(), Command{Kind: CommandResume, IDs: []string{id}}); err == nil {
				t.Fatal("command admitted during maintenance")
			}
			if _, err := m.Import(t.Context(), Import{Source: Source{Identity: m.state.Tasks[0].Source.Identity}}); err == nil {
				t.Fatal("import admitted during maintenance")
			}
			update()
			if m.Snapshot().Quiesced || !m.active[id] {
				t.Fatal("last hold release did not restore admission")
			}
		})
	}
}

func TestFailedQuiesceNeedsReloadAfterRelease(t *testing.T) {
	m := observedManager(t, Observation{Phase: PhaseMetadata})
	id := add(t, m, "save-failure", true)
	path := m.path
	m.path = filepath.Join(t.TempDir(), "blocked", "session.json")
	if err := os.WriteFile(filepath.Dir(m.path), []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	release, err := m.Quiesce()
	if err == nil {
		t.Fatal("expected save failure")
	}
	m.path = path
	release()
	if !m.Snapshot().Quiesced || m.active[id] {
		t.Fatal("release bypassed a failed save")
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().Quiesced || !m.active[id] {
		t.Fatal("reload did not recover the failed save")
	}
}

func TestRejectedNotificationDoesNotPublish(t *testing.T) {
	m := observedManager(t, Observation{Phase: PhaseMetadata})
	id := add(t, m, "notification", false)
	changes, off := m.Watch()
	defer off()
	release, err := m.Quiesce()
	defer release()
	if err != nil {
		t.Fatal(err)
	}
	<-changes
	if err := m.Execute(t.Context(), Command{Kind: CommandNotified, IDs: []string{id}}); !errors.Is(err, ErrQuiesced) {
		t.Fatalf("notification acknowledgement did not defer maintenance: %v", err)
	}
	select {
	case <-changes:
		t.Fatal("rejected acknowledgement republished itself")
	default:
	}
}

func TestNotificationAcknowledgesOnlyDisplayedEpoch(t *testing.T) {
	m := observedManager(t, Observation{})
	id := add(t, m, "two-completions", false)
	m.state.Tasks[0].Epoch = 2
	m.publish()
	if err := m.Execute(t.Context(), Command{Kind: CommandNotified, IDs: []string{id}, Epoch: 1}); err != nil {
		t.Fatal(err)
	}
	if got := m.Snapshot().Tasks[0].Notified; got != 1 {
		t.Fatalf("old callback acknowledged a newer completion: %d", got)
	}
	if err := m.Execute(t.Context(), Command{Kind: CommandNotified, IDs: []string{id}}); err != nil {
		t.Fatal(err)
	}
	if got := m.Snapshot().Tasks[0].Notified; got != 2 {
		t.Fatalf("legacy current-epoch acknowledgement changed: %d", got)
	}
}
func TestFailedRehashClearsCompleted(t *testing.T) {
	m := observedManager(t, Observation{Phase: "waiting", Files: []File{{Path: "a", Size: 10, Done: 5}}})
	id := addPayload(t, m, "a")
	m.state.Tasks[0].Completed = true
	m.tick()
	if m.Snapshot().Tasks[0].Completed {
		t.Error("incomplete rehash retained completed flag")
	}
	exec(t, m, "pause", id)
	if got := m.Snapshot().Tasks[0].Done; got != 5 {
		t.Errorf("pause changed verified progress from 5/10 to %d/10", got)
	}
}
func TestOnlyLatestPauseBatchResumes(t *testing.T) {
	m := observedManager(t, Observation{Phase: "metadata"})
	a := add(t, m, "a", true)
	exec(t, m, "pauseAll")
	_ = add(t, m, "b", true)
	exec(t, m, "pauseAll")
	exec(t, m, "resumeBatch")
	for _, task := range m.Snapshot().Tasks {
		if task.ID == a && task.Run {
			t.Fatal("Resume Batch resumed a task from an older pause-all batch")
		}
	}
}

func TestSkippedFilesDoNotReserveFullSize(t *testing.T) {
	m := observedManager(t, Observation{})
	dir := t.TempDir()
	free, err := files.FreeSpace(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.Import(context.Background(), Import{Source: Source{Name: "partial", PieceLength: 16384, Identity: Identity{V1: "partial"}, Meta: []byte("fixture"), Files: []File{{Path: "selected", Size: 1, Priority: 1}, {Path: "skipped", Offset: 1, Size: free + 1, Priority: 0}}}, Destination: dir, SeedRatio: 2})
	if err != nil {
		t.Fatalf("one-byte selection rejected because skipped file exceeds free space: %v", err)
	}
}

func TestMetadataLimitSurvivesPriorityChange(t *testing.T) {
	m := observedManager(t, Observation{Phase: "metadata"})
	_ = add(t, m, "a", true)
	_ = add(t, m, "b", true)
	c := add(t, m, "c", true)
	exec(t, m, CommandStartFirst, c)
	if got := m.engine.(*observedEngine).peak; got > 2 {
		t.Fatalf("priority change left %d active metadata handles; limit is two", got)
	}
}

func TestReloadUsesUpdatedRestorePreference(t *testing.T) {
	m := observedManager(t, Observation{Phase: PhaseMetadata})
	id := add(t, m, "pending", true)
	settings := config.Default()
	settings.Restore = false
	if err := m.ReloadWithSettings(settings); err != nil {
		t.Fatal(err)
	}
	if m.active[id] || !m.HasPendingRunIntent() {
		t.Fatal("reload with automatic restore disabled started or lost the pending task")
	}
	settings.Restore = true
	if err := m.ReloadWithSettings(settings); err != nil {
		t.Fatal(err)
	}
	if !m.active[id] {
		t.Fatal("reload with automatic restore enabled did not start pending work")
	}
}

func TestStartFirstClearsPauseBatchAndOverridesSeedingLimit(t *testing.T) {
	m := observedManager(t, Observation{})
	id := add(t, m, "batch", true)
	exec(t, m, CommandPauseAll)
	exec(t, m, CommandStartFirst, id)
	if task := m.Snapshot().Tasks[0]; !task.Run || task.Batch || task.Reason != "" {
		t.Fatalf("start first kept the previous batch state: %+v", task.Record)
	}
	exec(t, m, CommandRemove, id)

	m.engine.(*observedEngine).observation = Observation{Phase: PhaseSeeding, Files: []File{{Size: 10, Done: 10}}}
	id = addPayload(t, m, "retired")
	if err := m.Execute(t.Context(), Command{Kind: CommandSeedRatio, IDs: []string{id}, Ratio: 0}); err != nil {
		t.Fatal(err)
	}
	if m.state.Tasks[0].Run {
		t.Fatal("fixture did not stop at its seeding limit")
	}
	exec(t, m, CommandStartFirst, id)
	m.tick()
	if r := m.state.Tasks[0]; !r.Run || !r.SeedOverride || r.Reason != "" {
		t.Fatalf("start first did not resume the completed transfer: %+v", r)
	}
}

func TestSeedPolicyUpdatesPreserveOtherField(t *testing.T) {
	m := observedManager(t, Observation{})
	id := add(t, m, "seed", false)
	for _, command := range []Command{
		{Kind: CommandSeedRatio, IDs: []string{id}, Ratio: 3},
		{Kind: CommandSeedDuration, IDs: []string{id}, SeedLimitSeconds: 7200},
	} {
		if err := m.Execute(t.Context(), command); err != nil {
			t.Fatal(err)
		}
	}
	if task := m.Snapshot().Tasks[0]; task.SeedRatio != 3 || task.SeedLimitSeconds != 7200 {
		t.Fatalf("queued seeding policy edits interfered: %+v", task.Record)
	}
}

func TestSchedulerKeepsVerifyingSeedingAndProgressingTasks(t *testing.T) {
	for _, phase := range []string{"verifying", "seeding", "downloading"} {
		t.Run(phase, func(t *testing.T) {
			observation := Observation{Phase: Phase(phase), Files: []File{{Path: "a", Size: 10}}}
			if phase == "seeding" {
				observation.Files[0].Done = 10
			}
			m := observedManager(t, observation)
			m.settings.Concurrent = 1
			a := addPayload(t, m, "a")
			_ = addPayload(t, m, "b")
			s := m.samples[a]
			s.since = time.Now().Add(-10 * time.Minute)
			m.samples[a] = s
			if phase == "downloading" {
				m.engine.(*observedEngine).observation.Downloaded = 1
			}
			m.tick()
			if !m.active[a] {
				t.Fatal("active work was treated as stalled")
			}
		})
	}
}
func TestPauseDuringRehashPreservesObservedProgress(t *testing.T) {
	m := observedManager(t, Observation{Phase: "verifying", Files: []File{{Path: "a", Size: 10, Done: 5}}})
	id := addPayload(t, m, "a")
	m.state.Tasks[0].Completed = true
	m.tick()
	exec(t, m, "pause", id)
	task := m.Snapshot().Tasks[0]
	if task.Completed || task.Done != 5 {
		t.Fatalf("published unverified completion: %+v", task)
	}
}
func TestUnchangedRehashDoesNotRepeatCompletionNotification(t *testing.T) {
	m := observedManager(t, Observation{Phase: "verifying", Files: []File{{Path: "a", Size: 10, Done: 5}}})
	_ = addPayload(t, m, "a")
	m.state.Tasks[0].Completed = true
	m.state.Tasks[0].Epoch = 1
	m.state.Tasks[0].Notified = 1
	m.tick()
	m.engine.(*observedEngine).observation = Observation{Phase: "waiting", Files: []File{{Path: "a", Size: 10, Done: 10}}}
	m.tick()
	task := m.Snapshot().Tasks[0]
	if !task.Completed || task.Epoch != 1 {
		t.Fatalf("rehash generated another completion: %+v", task)
	}
}
func TestTickHonorsMaintenanceAndRecovery(t *testing.T) {
	for _, recovery := range []bool{false, true} {
		m := observedManager(t, Observation{Phase: "metadata"})
		id := add(t, m, "a", true)
		_ = m.stop(id)
		if recovery {
			m.loadErr = errors.New("reload required")
		} else {
			m.barrier = true
		}
		m.tick()
		if m.active[id] {
			t.Fatal("tick bypassed admission barrier")
		}
	}
}

func TestRepeatedPrioritizationSurvivesReload(t *testing.T) {
	m := observedManager(t, Observation{Phase: "waiting", Files: []File{{Size: 10}}})
	m.settings.Concurrent = 1
	a := addPayload(t, m, "a")
	b := addPayload(t, m, "b")
	c := addPayload(t, m, "c")
	for _, id := range []string{a, b, a, c, b} {
		exec(t, m, CommandStartFirst, id)
		if len(m.active) != 1 || !m.active[id] {
			t.Fatalf("latest priority %s not admitted: %v", id, m.active)
		}
	}
	if err := m.Reload(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{b, c, a} {
		if !m.active[id] {
			t.Fatalf("queue order lost after reload; expected %s", id)
		}
		exec(t, m, "pause", id)
	}
}

func TestFilePriorityPreservesCompletionEpoch(t *testing.T) {
	m := observedManager(t, Observation{Phase: "waiting", Files: []File{{Size: 10, Done: 10}}})
	id := addPayload(t, m, "a")
	m.tick()
	exec(t, m, "notified", id)
	epoch := m.state.Tasks[0].Epoch
	for _, priority := range []int{2, 1, 1} {
		if err := m.Execute(t.Context(), Command{Kind: CommandPriority, IDs: []string{id}, FileIndex: 0, Priority: priority}); err != nil {
			t.Fatal(err)
		}
		engine := m.engine.(*observedEngine)
		engine.observation.Phase = "verifying"
		engine.observation.Files[0].Done = 5
		m.tick()
		engine.observation.Phase = "waiting"
		engine.observation.Files[0].Done = 10
		m.tick()
		task := m.Snapshot().Tasks[0]
		if !task.Completed || task.Epoch != epoch || task.Notified != epoch {
			t.Fatalf("priority %d repeated completion: %+v", priority, task)
		}
	}
}

func TestSelectingAnotherFileClearsCompletion(t *testing.T) {
	m := observedManager(t, Observation{Phase: "waiting", Files: []File{{Size: 10, Done: 10}, {Size: 10}}})
	id, err := m.Import(t.Context(), Import{Source: Source{Name: "selection", Identity: Identity{V1: "selection"}, Meta: []byte("fixture"),
		Files: []File{{Path: "a", Size: 10, Priority: 1}, {Path: "b", Size: 10}}}, Destination: t.TempDir(), Run: true, SeedRatio: 2})
	if err != nil {
		t.Fatal(err)
	}
	m.tick()
	epoch := m.state.Tasks[0].Epoch
	if err = m.Execute(t.Context(), Command{Kind: CommandPriority, IDs: []string{id}, FileIndex: 1, Priority: 1}); err != nil {
		t.Fatal(err)
	}
	m.tick()
	if m.Snapshot().Tasks[0].Completed {
		t.Fatal("newly selected incomplete file retained completion")
	}
	m.engine.(*observedEngine).observation.Files[1].Done = 10
	m.tick()
	if task := m.Snapshot().Tasks[0]; !task.Completed || task.Epoch != epoch+1 {
		t.Fatalf("newly completed selection did not publish completion: %+v", task)
	}
}

type trackerEngine struct {
	fakeEngine
	announced string
	super     bool
}

func (e *trackerEngine) Reannounce(id string)                   { e.announced = id }
func (e *trackerEngine) SetSuperSeeding(_ string, enabled bool) { e.super = enabled }

func TestReannounceAndSuperSeeding(t *testing.T) {
	m, dir := manager(t)
	m.cancel()
	<-m.done
	e := &trackerEngine{fakeEngine: fakeEngine{running: map[string]bool{}}}
	m.engine = e
	id := addPayload(t, m, "payload")
	rev := m.Snapshot().Revision
	exec(t, m, CommandReannounce, id)
	if e.announced != id || m.Snapshot().Revision != rev {
		t.Fatal("reannounce must use the active handle without persisting")
	}
	cmd := Command{Kind: CommandSuperSeeding, IDs: []string{id}, SuperSeeding: true}
	if err := m.Execute(t.Context(), cmd); err != nil {
		t.Fatal(err)
	}
	if !e.super || !m.Snapshot().Tasks[0].SuperSeeding || !e.running[id] {
		t.Fatal("live super-seeding update lost")
	}
	path := m.path
	m.path = filepath.Join(path, "blocked")
	cmd.SuperSeeding = false
	if err := m.Execute(t.Context(), cmd); err == nil || !e.super || !m.Snapshot().Tasks[0].SuperSeeding {
		t.Fatal("unsaved policy reached engine")
	}
	m.path = path
	exec(t, m, CommandPause, id)
	e.announced = ""
	if err := m.Execute(t.Context(), Command{Kind: CommandReannounce, IDs: []string{id}}); err == nil || e.announced != "" {
		t.Fatal("inactive task announced")
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(dir, &fakeEngine{running: map[string]bool{}}, config.Default(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if task := restored.Snapshot().Tasks[0]; !task.SuperSeeding || task.Run {
		t.Fatal("policy or pause not restored")
	}
	if err := restored.Execute(t.Context(), cmd); err != nil {
		t.Fatal(err)
	}
	if task := restored.Snapshot().Tasks[0]; task.SuperSeeding || task.Run {
		t.Fatal("changing policy resumed paused task")
	}
}
