package codec_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type encodeCase struct {
	name string
	spec state.Spec
}

func (c encodeCase) run(t *testing.T) {
	port, host := rootfix.NewPort(t)
	id, err := port.Create(c.spec)
	rootfix.RequireNoError(t, err)
	listed, err := host.Threads.List(c.spec.Folder)
	rootfix.RequireNoError(t, err)
	want := thread.ThreadInfo{ID: id, SpaceID: c.spec.SpaceID, State: "pending"}
	if c.spec.Prompt != nil {
		want.Title = *c.spec.Prompt
	}
	if c.spec.Provider != nil {
		want.Provider = *c.spec.Provider
	}
	if len(listed) != 1 || listed[0].ID != id {
		t.Fatalf("listed = %+v", listed)
	}
	got := thread.ThreadInfo{ID: listed[0].ID, SpaceID: listed[0].SpaceID, State: listed[0].State, Title: listed[0].Title, Provider: listed[0].Provider}
	if got != want {
		t.Fatalf("created = %+v, want %+v", got, want)
	}
}

func TestCreateEncodesTheSpec(t *testing.T) {
	cases := []encodeCase{
		{name: "without options", spec: state.Spec{SpaceID: "s1", Folder: "wt:/b"}},
		{name: "with options", spec: state.Spec{SpaceID: "s2", Folder: "wt:/c", Prompt: rootfix.Text("go"), Provider: rootfix.Text("codex")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
