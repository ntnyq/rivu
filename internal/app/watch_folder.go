package app

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/ntnyq/rivu/internal/config"
	"github.com/ntnyq/rivu/internal/files"
	"github.com/ntnyq/rivu/internal/session"
	torrentengine "github.com/ntnyq/rivu/internal/torrent"
	"github.com/ntnyq/rivu/internal/watchfolder"
)

const (
	watchRescan = time.Minute
	watchSettle = 2 * time.Second
)

func (a *application) watchFolder(ctx context.Context) {
	for ctx.Err() == nil {
		s := a.store.Snapshot()
		if s.WatchEnabled {
			a.watchDirectory(ctx, s)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-a.watchSettings:
		}
	}
}

// Each settings change starts a new watch and discards pending reads from
// the previous folder. No scan runs concurrently with another import.
func (a *application) watchDirectory(parent context.Context, s config.Settings) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	journal := filepath.Join(filepath.Dir(a.store.Path()), "watch-folder.json")
	ticker := time.NewTicker(watchRescan)
	defer ticker.Stop()
	events := folderEvents(ctx, s.WatchFolder)
	var w watchfolder.Watcher
	var settle <-chan time.Time
	var lastError string
	scan := func(names []string) {
		err := a.session.MigrateWatchJournal(journal)
		if err == nil {
			err = w.ScanFiles(ctx, s.WatchFolder, names, func(ctx context.Context, path, key string, data []byte) error {
				return a.importWatched(ctx, s, path, key, data)
			})
		}
		if err == nil {
			lastError = ""
		} else if !errors.Is(err, session.ErrQuiesced) && !errors.Is(err, context.Canceled) && err.Error() != lastError {
			lastError = err.Error()
			mygo.RunOnMain(func() { a.report(err) })
		}
		if settle == nil && w.HasPending() {
			settle = time.After(watchSettle)
		}
	}
	scan(nil)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.watchSettings:
			return
		case <-ticker.C:
			if events == nil {
				events = folderEvents(ctx, s.WatchFolder)
			}
			scan(nil)
		case <-settle:
			settle = nil
			if w.HasPending() {
				scan(w.Pending())
			}
		case batch, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			scan(changedTorrents(batch))
		}
	}
}

// A failed watch leaves periodic reconciliation active. Only the controller
// reads files and submits imports, serializing events with the stability check.
func folderEvents(ctx context.Context, folder string) <-chan []mygo.FileEvent {
	watcher, err := mygo.WatchFiles(ctx, folder, mygo.FileWatchOptions{
		Debounce: 350 * time.Millisecond,
		Ignore:   func(path string, dir bool) bool { return dir || !strings.EqualFold(filepath.Ext(path), ".torrent") },
	})
	if err != nil {
		return nil
	}
	events := make(chan []mygo.FileEvent)
	go func() {
		defer close(events)
		defer watcher.Close()
		for {
			batch, err := watcher.Next(ctx)
			if err != nil {
				return
			}
			select {
			case events <- batch:
			case <-ctx.Done():
				return
			}
		}
	}()
	return events
}

func changedTorrents(batch []mygo.FileEvent) []string {
	names := map[string]bool{}
	for _, event := range batch {
		if event.Path == "." || event.Op == mygo.FileHint {
			return nil
		}
		names[event.Path] = true
		if event.OldPath != "" {
			names[event.OldPath] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}

func (a *application) importWatched(ctx context.Context, s config.Settings, path, key string, data []byte) error {
	if a.session.Watched(key) {
		return nil
	}
	source, err := (torrentengine.Parser{}).ParseBytes(path, data)
	if err != nil {
		return err
	}
	if config.IsDefaultDestination(s.Destination) {
		if err := files.CreateDownloadDirectory(s.Destination); err != nil {
			return err
		}
	}
	var tags []string
	if s.WatchTag != "" {
		tags = []string{s.WatchTag}
	}
	_, err = a.session.Import(ctx, session.Import{WatchKey: key, Source: source, Destination: s.Destination, Run: true, SeedRatio: s.SeedRatio, SeedLimitSeconds: s.SeedLimitSeconds, Tags: tags})
	return err
}
