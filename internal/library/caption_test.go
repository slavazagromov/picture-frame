package library_test

import (
	"log/slog"
	"os"
	"testing"

	"github.com/MateEke/picture-frame/internal/library"
)

func TestCaptionStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	log := slog.New(slog.DiscardHandler)

	s := library.LoadCaptionStore(log, root)
	a := library.Asset{ID: "11111111-1111-1111-1111-111111111111", Version: "abc", Info: library.PhotoInfo{Taken: "2021-05-01", Place: "Rome, Italy"}}
	bare := library.Asset{ID: "22222222-2222-2222-2222-222222222222", Version: "def"}
	s.Replace([]library.Asset{a, bare})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}

	again := library.LoadCaptionStore(log, root)
	if got := again.Info(library.SyncedFilename(a)); got != a.Info {
		t.Fatalf("reloaded caption = %+v", got)
	}
	if got := again.Info(library.SyncedFilename(bare)); !got.Empty() {
		t.Fatalf("photo without info should have no caption: %+v", got)
	}

	// Replace drops photos no longer in the album.
	again.Replace(nil)
	if got := again.Info(library.SyncedFilename(a)); !got.Empty() {
		t.Fatalf("stale caption kept: %+v", got)
	}
}

func TestCaptionStoreCorruptIndexStartsEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/.caption-index.json", []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, _ := os.OpenRoot(dir)
	defer root.Close()
	s := library.LoadCaptionStore(slog.New(slog.DiscardHandler), root)
	if got := s.Info("x.jpg"); !got.Empty() {
		t.Fatalf("expected empty, got %+v", got)
	}
}

func TestNilCaptionStoreIsSafe(t *testing.T) {
	var s *library.CaptionStore
	if got := s.Info("x.jpg"); !got.Empty() {
		t.Fatal("nil store should return empty info")
	}
}
