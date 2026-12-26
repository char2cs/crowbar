package handover_test

import (
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want ...unsafe.Pointer,
) {
	t.Helper()
	if len(r) != len(want) {
		t.Fatalf("released %d buffers, want %d", len(r), len(want))
	}
	for _, held := range want {
		if r[held] != 1 {
			t.Fatalf("buffer released %d times, want once", r[held])
		}
	}
}

func host(text string) string {
	return string([]byte(text))
}

func data(text string) unsafe.Pointer {
	return unsafe.Pointer(unsafe.StringData(text))
}

type textCase struct {
	name string
	held string
	want int
}

func (tc textCase) run(t *testing.T) {
	freed := released{}
	copied := handover.Text(freed.release, tc.held)
	if copied != tc.held || len(freed) != tc.want {
		t.Fatalf("copied %q, released %d", copied, len(freed))
	}
	shared := tc.want == 1 && data(copied) == data(tc.held)
	if shared {
		t.Fatal("the copy shares the released buffer")
	}
}

func TestTextCopiesAndReleasesOnce(t *testing.T) {
	cases := []textCase{
		{"text", host("branch"), 1},
		{"empty", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestOptionalReleasesAPresentText(t *testing.T) {
	freed := released{}
	held := host("main")
	got := handover.Optional(freed.release, cm.Some(held))
	if got == nil || *got != "main" {
		t.Fatalf("got %v", got)
	}
	freed.requireOnce(t, data(held))
	if none := handover.Optional(freed.release, cm.None[string]()); none != nil {
		t.Fatalf("none = %q", *none)
	}
	freed.requireOnce(t, data(held))
}

func TestPairReleasesBothTexts(t *testing.T) {
	freed := released{}
	held := [2]string{host("key"), host("value")}
	got := handover.Pair(freed.release, held)
	if got != held {
		t.Fatalf("got %v", got)
	}
	freed.requireOnce(t, data(held[0]), data(held[1]))
}
