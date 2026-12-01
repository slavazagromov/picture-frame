package immich

import "testing"

func strp(s string) *string { return &s }

func TestPhotoInfo(t *testing.T) {
	b := timelineBucket{
		ID:               []string{"a", "b", "c"},
		FileCreatedAt:    []string{"2019-07-05T02:30:00.000Z", "bad", "2020-01-01T00:00:00Z"},
		LocalOffsetHours: []float64{-5, 0},
		City:             []*string{strp("Gulf Shores"), nil},
		Country:          []*string{strp("United States"), strp(" ")},
	}
	// 02:30 UTC on Jul 5 is still Jul 4 locally at UTC-5.
	if got := photoInfo(b, 0); got.Taken != "2019-07-04" || got.Place != "Gulf Shores, United States" {
		t.Fatalf("asset 0: %+v", got)
	}
	if got := photoInfo(b, 1); !got.Empty() {
		t.Fatalf("asset 1 should be empty: %+v", got)
	}
	// Immich v3 sends zone-less local times; no offset is applied to them.
	v3 := timelineBucket{ID: []string{"d"}, FileCreatedAt: []string{"2026-09-22T01:25:14.627"}, LocalOffsetHours: []float64{-5}}
	if got := photoInfo(v3, 0); got.Taken != "2026-09-22" {
		t.Fatalf("v3 zone-less date: %+v", got)
	}
	// Short optional columns are tolerated.
	if got := photoInfo(b, 2); got.Taken != "2020-01-01" || got.Place != "" {
		t.Fatalf("asset 2: %+v", got)
	}
}
