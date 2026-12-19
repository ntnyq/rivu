package watchfolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidFileDoesNotBlockOtherImports(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.torrent", "b.torrent"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var w Watcher
	count := 0
	submit := func(_ context.Context, path, _ string, data []byte) error {
		if filepath.Base(path) == "a.torrent" {
			return errors.New("invalid torrent")
		}
		if string(data) != "b.torrent" {
			t.Fatal("unexpected stable bytes")
		}
		count++
		return nil
	}
	if err := w.Scan(t.Context(), dir, submit); err != nil {
		t.Fatal(err)
	}
	if w.Scan(t.Context(), dir, submit) == nil || count != 1 {
		t.Fatal("valid import blocked by invalid file")
	}
}

func TestStableContentAndRetry(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "test.torrent")
	if err := os.WriteFile(source, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	var w Watcher
	var keys []string
	fail := false
	submit := func(_ context.Context, path, key string, _ []byte) error {
		if fail {
			return errors.New("save failed")
		}
		if path != source || key == "" {
			t.Fatalf("invalid watched input %q, %q", path, key)
		}
		keys = append(keys, key)
		return nil
	}
	scan := func() {
		t.Helper()
		if err := w.Scan(t.Context(), dir, submit); err != nil {
			t.Fatal(err)
		}
	}
	scan()
	if len(keys) != 0 {
		t.Fatal("imported before stable")
	}
	scan()
	if len(keys) != 1 {
		t.Fatal("not imported")
	}
	if err := os.WriteFile(source, []byte("second"), 0600); err != nil {
		t.Fatal(err)
	}
	scan()
	fail = true
	if w.Scan(t.Context(), dir, submit) == nil {
		t.Fatal("failure hidden")
	}
	fail = false
	scan()
	if len(keys) != 2 || keys[0] == keys[1] {
		t.Fatal("changed content did not get a distinct key after retry")
	}
}

func TestChangedFilesSettleIndependently(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.torrent", "first")
	write("b.TORRENT", "other")
	var w Watcher
	var submitted []string
	scan := func(names []string) {
		t.Helper()
		if err := w.ScanFiles(t.Context(), dir, names, func(_ context.Context, path, key string, data []byte) error {
			submitted = append(submitted, filepath.Base(path)+"="+string(data))
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	scan(nil)
	write("a.torrent", "second")
	scan([]string{"a.torrent", "../outside.torrent"})
	if len(submitted) != 0 || len(w.Pending()) != 2 {
		t.Fatal("changed file submitted early", submitted, w.Pending())
	}
	scan([]string{"b.TORRENT"})
	if len(submitted) != 1 || submitted[0] != "b.TORRENT=other" {
		t.Fatal("unrelated file resubmitted", submitted)
	}
	if err := os.Rename(filepath.Join(dir, "a.torrent"), filepath.Join(dir, "c.torrent")); err != nil {
		t.Fatal(err)
	}
	scan([]string{"a.torrent", "c.torrent"})
	if pending := w.Pending(); len(pending) != 1 || pending[0] != "c.torrent" {
		t.Fatal("pending after rename", pending)
	}
	scan(w.Pending())
	if w.HasPending() || len(submitted) != 2 || submitted[1] != "c.torrent=second" {
		t.Fatal("missing settled rename", submitted)
	}
	write("missed.torrent", "missed")
	scan(nil)
	scan(w.Pending())
	if submitted[len(submitted)-1] != "missed.torrent=missed" {
		t.Fatal("full scan missed file", submitted)
	}
}
