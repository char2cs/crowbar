package handover_test

import (
	"reflect"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

func TestValuesCopiesAndReleasesTheBuffer(t *testing.T) {
	freed := released{}
	held := []byte("content")
	got := handover.Values(freed.release, cm.ToList(held))
	if string(got) != "content" || &got[0] == &held[0] {
		t.Fatalf("got %q", got)
	}
	freed.requireOnce(t, unsafe.Pointer(&held[0]))
	if empty := handover.Values(freed.release, cm.ToList([]byte{})); empty != nil {
		t.Fatalf("empty = %v", empty)
	}
	freed.requireOnce(t, unsafe.Pointer(&held[0]))
}

func TestRecordsDecodesEachElementThenReleasesTheBuffer(t *testing.T) {
	freed := released{}
	held := []string{host("a"), host("b")}
	got := handover.Records(freed.release, cm.ToList(held), handover.Text[string])
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("got %v", got)
	}
	freed.requireOnce(t, unsafe.Pointer(&held[0]), data(held[0]), data(held[1]))
	if empty := handover.Records(freed.release, cm.ToList([]string{}), handover.Text[string]); empty == nil || len(empty) != 0 {
		t.Fatalf("empty = %v", empty)
	}
}
