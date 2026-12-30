package subtree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

func TestAnchor_Holds(t *testing.T) {
	anchor := subtree.Anchor{Entries: []string{"/a/b"}}
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "an entry", path: "/a/b", want: true},
		{name: "an entry spelled with a double slash", path: "//a/b", want: true},
		{name: "what is beside an entry", path: "/a/c"},
		{name: "what is in an entry", path: "/a/b/c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, anchor.Holds(tt.path))
		})
	}
}

func toldOf(
	op stream.Op,
) (
	told string,
) {
	anchor := subtree.Anchor{
		Touched: func() { told = "touched" },
		Taken:   func() { told = "taken" },
	}
	anchor.Tell(op)
	return told
}

func TestAnchor_Tell(t *testing.T) {
	tests := []struct {
		name string
		op   stream.Op
		want string
	}{
		{name: "removed", op: stream.OpRemove, want: "taken"},
		{name: "renamed away", op: stream.OpRename, want: "taken"},
		{name: "made", op: stream.OpCreate, want: "touched"},
		{name: "attributes changed", op: stream.OpChmod, want: "touched"},
		{name: "written", op: stream.OpWrite, want: "touched"},
		{name: "only to be looked at", want: "touched"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, toldOf(tt.op))
		})
	}
}
