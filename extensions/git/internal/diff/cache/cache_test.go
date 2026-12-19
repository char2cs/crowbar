package cache_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
)

func TestGetLoadsOnceAndRemembersByKey(t *testing.T) {
	failure := errors.New("load failed")
	tests := []struct {
		name      string
		keys      []cache.Key
		loadFails bool
		wantLoads int
		wantErr   error
	}{
		{name: "same key loads once", keys: []cache.Key{{Dir: "a"}, {Dir: "a"}}, wantLoads: 1},
		{name: "distinct keys load each", keys: []cache.Key{{Dir: "a"}, {Dir: "a", Head: "h"}}, wantLoads: 2},
		{name: "failed load is not remembered", keys: []cache.Key{{Dir: "a"}, {Dir: "a"}}, loadFails: true, wantLoads: 2, wantErr: failure},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loads := 0
			load := func(key cache.Key) (string, error) {
				loads++
				if tc.loadFails {
					return "", failure
				}
				return key.Dir, nil
			}
			values := cache.New[string]()
			var err error
			for _, key := range tc.keys {
				_, err = values.Get(key, load)
			}
			if !errors.Is(err, tc.wantErr) || loads != tc.wantLoads {
				t.Fatalf("loads=%d err=%v, want loads=%d err=%v", loads, err, tc.wantLoads, tc.wantErr)
			}
		})
	}
}

func TestGetEvictsOldestBeyondCapacity(t *testing.T) {
	loads := 0
	load := func(key cache.Key) (string, error) {
		loads++
		return key.Dir, nil
	}
	values := cache.New[string]()
	const filled = 33
	for i := range filled {
		_, _ = values.Get(cache.Key{Dir: strconv.Itoa(i)}, load)
	}
	_, _ = values.Get(cache.Key{Dir: "0"}, load)
	if loads != filled+1 {
		t.Fatalf("loads = %d, want %d", loads, filled+1)
	}
}
