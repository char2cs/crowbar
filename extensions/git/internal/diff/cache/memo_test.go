package cache_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
)

type getLoadsOnceAndRemembersByKeyCase struct {
	name      string
	keys      []cache.Key
	loadErr   error
	wantLoads int
	wantErr   error
}

func countingLoad(
	loads *int,
	failure error,
) func(key cache.Key) (
	string,
	error,
) {
	return func(key cache.Key) (
		string,
		error,
	) {
		*loads++
		if failure != nil {
			return "", failure
		}
		return key.Dir, nil
	}
}

func TestGetLoadsOnceAndRemembersByKey(t *testing.T) {
	failure := errors.New("load failed")
	tests := []getLoadsOnceAndRemembersByKeyCase{
		{name: "same key loads once", keys: []cache.Key{{Dir: "a"}, {Dir: "a"}}, wantLoads: 1},
		{name: "distinct keys load each", keys: []cache.Key{{Dir: "a"}, {Dir: "a", Head: "h"}}, wantLoads: 2},
		{name: "failed load is not remembered", keys: []cache.Key{{Dir: "a"}, {Dir: "a"}}, loadErr: failure, wantLoads: 2, wantErr: failure},
	}
	verify := func(
		t *testing.T,
		tc getLoadsOnceAndRemembersByKeyCase,
	) {
		t.Helper()
		loads := 0
		load := countingLoad(&loads, tc.loadErr)
		values := cache.New(textSize)
		var err error
		for _, key := range tc.keys {
			_, err = values.Get(key, load)
		}
		if !errors.Is(err, tc.wantErr) || loads != tc.wantLoads {
			t.Fatalf("loads=%d err=%v, want loads=%d err=%v", loads, err, tc.wantLoads, tc.wantErr)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

func textSize(text string) int { return len(text) }

type keepsCase struct {
	name      string
	count     int
	size      int
	again     int
	wantLoads int
}

func (tc keepsCase) run(t *testing.T) {
	loads := 0
	load := sizedLoad(&loads, tc.size)
	values := cache.New(textSize)
	for i := range tc.count {
		_, _ = values.Get(cache.Key{Dir: strconv.Itoa(i)}, load)
	}
	_, _ = values.Get(cache.Key{Dir: strconv.Itoa(tc.again)}, load)
	if loads != tc.wantLoads {
		t.Fatalf("loads = %d, want %d", loads, tc.wantLoads)
	}
}

func TestGetKeepsWhatFitsItsMemory(t *testing.T) {
	const half = cache.MostBytes/2 - 64
	cases := []keepsCase{
		{name: "many small values", count: 500, size: 10, again: 0, wantLoads: 500},
		{name: "two halves", count: 2, size: half, again: 0, wantLoads: 2},
		{name: "the oldest gives way", count: 3, size: half, again: 0, wantLoads: 4},
		{name: "the newest stays", count: 3, size: half, again: 2, wantLoads: 3},
		{name: "a value over the whole room is not kept", count: 1, size: cache.MostBytes + 1, again: 0, wantLoads: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func sizedLoad(
	loads *int,
	size int,
) func(key cache.Key) (
	string,
	error,
) {
	return func(cache.Key) (
		string,
		error,
	) {
		*loads++
		return strings.Repeat("x", size), nil
	}
}

func TestAValueTooLargeToKeepLeavesTheOthers(t *testing.T) {
	loads := 0
	values := cache.New(textSize)
	_, _ = values.Get(cache.Key{Dir: "small"}, sizedLoad(&loads, 1))
	_, _ = values.Get(cache.Key{Dir: "huge"}, sizedLoad(&loads, cache.MostBytes+1))
	_, _ = values.Get(cache.Key{Dir: "small"}, sizedLoad(&loads, 1))
	if loads != 2 {
		t.Fatalf("loads = %d, want 2", loads)
	}
}
