// Package watchfolder imports stable local torrent files without moving or deleting them.
package watchfolder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Watcher struct {
	previous map[string]string
	pending  map[string]bool
}

// Scan submits stable files with a path and content key for durable deduplication.
func (w *Watcher) Scan(ctx context.Context, folder string, submit func(context.Context, string, string, []byte) error) error {
	return w.ScanFiles(ctx, folder, nil, submit)
}

func (w *Watcher) HasPending() bool { return len(w.pending) > 0 }

// Pending lists files that need a second read even if no more events arrive.
func (w *Watcher) Pending() []string {
	return slices.Sorted(maps.Keys(w.pending))
}

// ScanFiles checks only the named entries. A nil list reconciles the entire
// folder, including files removed while native notifications were unavailable.
func (w *Watcher) ScanFiles(ctx context.Context, folder string, names []string, submit func(context.Context, string, string, []byte) error) error {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer root.Close()
	if w.previous == nil {
		w.previous = make(map[string]string)
		w.pending = make(map[string]bool)
	}
	if names == nil {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return err
		}
		present := make(map[string]bool)
		for _, entry := range entries {
			if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 && strings.EqualFold(filepath.Ext(entry.Name()), ".torrent") {
				names = append(names, entry.Name())
				present[filepath.Join(folder, entry.Name())] = true
			}
		}
		for path := range w.previous {
			if !present[path] {
				delete(w.previous, path)
				delete(w.pending, filepath.Base(path))
			}
		}
	}
	var failures []error
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		if filepath.Base(name) != name || !strings.EqualFold(filepath.Ext(name), ".torrent") {
			continue
		}
		path := filepath.Join(folder, name)
		previous := w.previous[path]
		delete(w.previous, path)
		delete(w.pending, name)
		stat, err := root.Lstat(name)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
			continue
		}
		if !stat.Mode().IsRegular() || stat.Size() > 16<<20 {
			continue
		}
		file, err := root.Open(name)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
			continue
		}
		current, err := file.Stat()
		if err != nil || !current.Mode().IsRegular() {
			file.Close()
			failures = append(failures, fmt.Errorf("cannot read %s", name))
			continue
		}
		data, err := io.ReadAll(io.LimitReader(file, (16<<20)+1))
		file.Close()
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if len(data) > 16<<20 {
			continue
		}
		hash := sha256.Sum256(data)
		fingerprint := hex.EncodeToString(hash[:])
		w.previous[path] = fingerprint
		key := path + ":" + fingerprint
		if previous != fingerprint {
			w.pending[name] = true
			continue
		}
		if err := submit(ctx, path, key, data); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", name, err))
		}
	}
	return errors.Join(failures...)
}
