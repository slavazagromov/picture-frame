package immich

import (
	"context"
	"net/url"
	"testing"
)

func TestGetTimelineBucketRetriesOtherFormatOn400(t *testing.T) {
	for _, tc := range []struct{ listed, want string }{
		{"2026-09-01", "2026-09-01T00:00:00.000Z"},
		{"2026-09-01T00:00:00.000Z", "2026-09-01"},
	} {
		var seen []string
		get := func(_ context.Context, _ string, q url.Values, _ any) error {
			seen = append(seen, q.Get("timeBucket"))
			if len(seen) == 1 {
				return &httpError{Status: 400}
			}
			return nil
		}
		if err := getTimelineBucket(context.Background(), get, "album", tc.listed, nil); err != nil {
			t.Fatal(err)
		}
		if len(seen) != 2 || seen[0] != tc.listed || seen[1] != tc.want {
			t.Fatalf("%s: requests %v", tc.listed, seen)
		}
	}
}

func TestGetTimelineBucketNoRetryOnOtherErrors(t *testing.T) {
	calls := 0
	get := func(context.Context, string, url.Values, any) error { calls++; return &httpError{Status: 500} }
	if err := getTimelineBucket(context.Background(), get, "album", "2026-09-01", nil); err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
