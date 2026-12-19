package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestChangedTorrents(t *testing.T) {
	batch := []mygo.FileEvent{
		{Op: mygo.FileRename, OldPath: "one.torrent", Path: "two.torrent"},
		{Op: mygo.FileWrite, Path: "two.torrent"},
		{Op: mygo.FileCreate, Path: "three.torrent"},
	}
	if got := changedTorrents(batch); !slices.Equal(got, []string{"one.torrent", "three.torrent", "two.torrent"}) {
		t.Fatal(got)
	}
	if changedTorrents(append(batch, mygo.FileEvent{Op: mygo.FileHint, Path: "."})) != nil {
		t.Fatal("lost full scan hint")
	}
}

func TestNativeTorrentFolderEvents(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	events := folderEvents(ctx, dir)
	if events == nil {
		t.Skip("native watch unavailable")
	}
	temp := filepath.Join(dir, "download.tmp")
	if err := os.WriteFile(temp, []byte("payload"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(temp, filepath.Join(dir, "new.TORRENT")); err != nil {
		t.Fatal(err)
	}
	select {
	case batch, ok := <-events:
		if !ok || !slices.Contains(changedTorrents(batch), "new.TORRENT") {
			t.Fatalf("missing rename into folder: %+v", batch)
		}
	case <-ctx.Done():
		t.Fatal("no native file event")
	}
	cancel()
	select {
	case _, ok := <-events:
		if ok {
			t.Fatal("watch still sending after cancellation")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("watch not stopped")
	}
}
