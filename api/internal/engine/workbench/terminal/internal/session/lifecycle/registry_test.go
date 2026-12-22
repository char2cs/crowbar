package lifecycle

import (
	"testing"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

func fixture() (
	reg *Registry,
	ents []*entry.Entry,
) {
	reg = NewRegistry()
	ents = []*entry.Entry{
		{ID: "a", Owner: domainterminal.Owner{SpaceID: "s1", ThreadID: "t1", FolderID: "f1"}},
		{ID: "b", Owner: domainterminal.Owner{SpaceID: "s1", ThreadID: "t1"}},
		{ID: "c", Owner: domainterminal.Owner{SpaceID: "s1"}},
	}
	for _, ent := range ents {
		reg.Register(ent)
	}
	return reg, ents
}

func TestRegistry_RegisterAndLookup(t *testing.T) {
	reg, ents := fixture()
	got, ok := reg.Lookup("b")
	assert.True(t, ok)
	assert.Same(t, ents[1], got)
	_, ok = reg.Lookup("missing")
	assert.False(t, ok)
	assert.ElementsMatch(t, []string{"a", "b", "c"}, reg.IDs())
	assert.Len(t, reg.Snapshot(), 3)
}

func TestRegistry_Unregister(t *testing.T) {
	reg, ents := fixture()
	reg.Unregister(ents[0])
	reg.Unregister(&entry.Entry{ID: "b", Owner: ents[1].Owner})
	assert.ElementsMatch(t, []string{"b", "c"}, reg.IDs())
	assert.ElementsMatch(t, []string{"b"}, reg.IDsOf("t1"))
}

func TestRegistry_IDsOf(t *testing.T) {
	reg, _ := fixture()
	tests := []struct {
		name string
		key  string
		want []string
	}{
		{name: "by thread", key: "t1", want: []string{"a", "b"}},
		{name: "by space", key: "s1", want: []string{"c"}},
		{name: "unknown", key: "zz", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.ElementsMatch(t, tt.want, reg.IDsOf(tt.key)) })
	}
}

func TestRegistry_ThreadEntries(t *testing.T) {
	reg, _ := fixture()
	assert.Len(t, reg.ThreadEntries("t1"), 2)
	assert.Empty(t, reg.ThreadEntries(""))
	assert.Empty(t, reg.ThreadEntries("s1"))
}

func TestRegistry_FolderSessions(t *testing.T) {
	reg, _ := fixture()
	assert.Equal(t, []domainterminal.FolderSession{{ID: "a", ThreadID: "t1"}}, reg.FolderSessions("f1"))
	assert.Empty(t, reg.FolderSessions(""))
	assert.Empty(t, reg.FolderSessions("zz"))
}

func TestRegistry_LiveSessionIsNilWithoutAProcess(t *testing.T) {
	reg, _ := fixture()
	assert.Nil(t, reg.LiveSession("a"))
	assert.Nil(t, reg.LiveSession("missing"))
}
