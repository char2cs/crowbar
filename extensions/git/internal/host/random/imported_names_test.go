package random_test

import (
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	port "github.com/char2cs/crowbar/extensions/git/internal/provision/port"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/naming"
	"github.com/char2cs/crowbar/extensions/git/internal/host/random"
)

var (
	_ port.Names   = random.Names(nil)
	_ naming.Names = random.Names(nil)
)

func TestShortEncodesTheRequestedRandomBytes(t *testing.T) {
	cases := []shortCase{
		{"hex digits", []uint8{0x0a, 0xff, 0x10, 0x7c}, "0aff107c"},
		{"zeros", []uint8{0, 0, 0, 0}, "00000000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type shortCase struct {
	name  string
	bytes []uint8
	want  string
}

func (tc shortCase) check(t *testing.T) {
	source := &byteSource{queue: [][]uint8{tc.bytes}}
	if got := random.New(source.imports()).Short(); got != tc.want {
		t.Fatalf("Short() = %q, want %q", got, tc.want)
	}
	if source.asked != 4 {
		t.Fatalf("asked for %d bytes, want 4", source.asked)
	}
}

func TestShortDrawsFreshBytesEachCall(t *testing.T) {
	source := &byteSource{queue: [][]uint8{{1, 2, 3, 4}, {5, 6, 7, 8}}}
	names := random.New(source.imports())
	if first, second := names.Short(), names.Short(); first == second {
		t.Fatalf("two calls returned %q", first)
	}
}

type byteSource struct {
	queue [][]uint8
	asked uint64
}

func (b *byteSource) imports() random.Imports {
	return random.Imports{Release: handover.Free, Bytes: b.next}
}

func (b *byteSource) next(length uint64) cm.List[uint8] {
	b.asked = length
	head := b.queue[0]
	b.queue = b.queue[1:]
	return cm.ToList(head)
}

func TestShortReleasesTheHostBytesOnce(t *testing.T) {
	freed := released{}
	names := random.New(random.Imports{
		Release: freed.release,
		Bytes: func(uint64) cm.List[uint8] {
			return cm.ToList([]byte{1, 2, 3, 4})
		},
	})
	if got := names.Short(); got != "01020304" {
		t.Fatalf("got %q", got)
	}
	freed.requireOnce(t, 1)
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
