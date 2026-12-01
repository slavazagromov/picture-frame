package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"sync"
)

// The leading dot keeps this out of the fs loader, syncedNameRe, and cleanTmp.
const captionIndexName = ".caption-index.json"

// PhotoInfo is the when-and-where of a photo, shown as a small kiosk caption.
// Taken is a local calendar date (YYYY-MM-DD); Place is "City, Country". Either
// may be empty.
type PhotoInfo struct {
	Taken string `json:"taken,omitempty"`
	Place string `json:"place,omitempty"`
}

// Empty reports whether there is nothing to caption.
func (p PhotoInfo) Empty() bool { return p.Taken == "" && p.Place == "" }

// CaptionStore maps synced filenames to their PhotoInfo, persisted as a JSON
// sidecar in the images directory. Only remote-synced photos carry captions;
// uploads have none. Safe for concurrent use.
type CaptionStore struct {
	log     *slog.Logger
	root    *os.Root
	mu      sync.Mutex
	byName  map[string]PhotoInfo
	flushMu sync.Mutex
}

// LoadCaptionStore reads the sidecar index from root (empty when absent or unreadable).
func LoadCaptionStore(log *slog.Logger, root *os.Root) *CaptionStore {
	s := &CaptionStore{log: log, root: root, byName: make(map[string]PhotoInfo)}
	f, err := root.OpenFile(captionIndexName, os.O_RDONLY, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return s
	}
	if err != nil {
		log.Warn("library: open caption index", "err", err)
		return s
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err == nil {
		err = json.Unmarshal(data, &s.byName)
	}
	if err != nil {
		// Captions are cosmetic and rebuilt on the next sync; never block startup.
		log.Warn("library: caption index unreadable, starting empty", "err", err)
		s.byName = make(map[string]PhotoInfo)
	}
	return s
}

// Info returns the caption for a filename (zero value when unknown).
func (s *CaptionStore) Info(name string) PhotoInfo {
	if s == nil {
		return PhotoInfo{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byName[name]
}

// Replace sets the captions to exactly those of the given remote assets.
func (s *CaptionStore) Replace(assets []Asset) {
	next := make(map[string]PhotoInfo, len(assets))
	for _, a := range assets {
		if a.Version == "" || a.Info.Empty() {
			continue
		}
		next[SyncedFilename(a)] = a.Info
	}
	s.mu.Lock()
	s.byName = next
	s.mu.Unlock()
}

// Flush persists the index atomically.
func (s *CaptionStore) Flush() error {
	s.flushMu.Lock()
	defer s.flushMu.Unlock()
	s.mu.Lock()
	data, err := json.Marshal(s.byName)
	s.mu.Unlock()
	if err != nil {
		return fmt.Errorf("library: encode caption index: %w", err)
	}
	tmp := captionIndexName + ".tmp"
	f, err := s.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("library: write caption index: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("library: write caption index: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("library: write caption index: %w", err)
	}
	if err := s.root.Rename(tmp, captionIndexName); err != nil {
		return fmt.Errorf("library: commit caption index: %w", err)
	}
	return nil
}
