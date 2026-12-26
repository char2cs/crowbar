package kv_test

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

func TestClientListsKeysByPrefixThroughTheImportTable(t *testing.T) {
	reader := storage.NewReviewReader(domainstorage.Table(seeded(t, "review/a/2", "review/a/1", "review/b/1")))
	cases := []struct {
		name   string
		prefix string
		want   []string
	}{
		{"one owner", "review/a/", []string{"review/a/1", "review/a/2"}},
		{"everything", "review/", []string{"review/a/1", "review/a/2", "review/b/1"}},
		{"nothing", "locks/", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			keys, err := reader.List(tc.prefix)
			requireNoError(t, err)
			requireEqual(t, slices.Equal(keys, tc.want), true)
		})
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func seeded(
	t *testing.T,
	keys ...string,
) *domainstorage.Storage {
	t.Helper()
	store, err := domainstorage.Seeded(keys...)
	requireNoError(t, err)
	return store
}

func TestClientReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	client := kv.New(kv.Imports{
		Release: freed.release,
		Get: func(string) cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], types.Error] {
			return cm.OK[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], types.Error]](
				cm.Some(witstorage.Entry{Value: cm.ToList([]byte("value")), Revision: 1}),
			)
		},
		List: func(string) cm.Result[witstorage.ErrorShape, cm.List[string], types.Error] {
			return cm.OK[cm.Result[witstorage.ErrorShape, cm.List[string], types.Error]](cm.ToList([]string{handed("one"), handed("two")}))
		},
	})
	_, found, err := client.Get("a")
	requireEqual(t, found, true)
	requireNoError(t, err)
	freed.requireOnce(t, 1)
	_, err = client.List("")
	requireNoError(t, err)
	freed.requireOnce(t, 4)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
