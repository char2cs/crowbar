package random_test

import (
	"testing"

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
	return random.Imports{Bytes: b.next}
}

func (b *byteSource) next(length uint64) cm.List[uint8] {
	b.asked = length
	head := b.queue[0]
	b.queue = b.queue[1:]
	return cm.ToList(head)
}
