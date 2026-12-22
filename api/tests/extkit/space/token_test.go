package space_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

func TestSeedResolvesTokens(t *testing.T) {
	tests := []struct {
		name    string
		pending []string
		values  string
		want    func(state model.State) string
	}{
		{
			name:   "space id",
			values: `{"name":"{space.id}"}`,
			want:   func(state model.State) string { return "board-" + state.Spaces[0] },
		},
		{
			name:   "space root",
			values: `{"name":"{space.root}"}`,
			want:   func(state model.State) string { return "board-" + state.Roots[state.Spaces[0]] },
		},
		{
			name:    "pending thread id",
			pending: []string{"first", "second"},
			values:  `{"name":"{thread.id}"}`,
			want:    func(state model.State) string { return "board-" + state.Threads[1].ID },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, "")
			subj.Pending = tt.pending
			subj.Seed = []session.Action{{ID: "sample.make", Values: json.RawMessage(tt.values), Origin: session.OriginUser}}
			require.NoError(t, offon.OffOn(ctx, sess, subj))
			state := model.ReadState(t, sess)
			require.Contains(t, model.OwnerKeys(state), tt.want(state))
		})
	}
}

func TestSeedRefusesUnknownToken(t *testing.T) {
	tests := []struct {
		name   string
		values string
		token  string
	}{
		{name: "unbound thread", values: `{"name":"{thread.id}"}`, token: "{thread.id}"},
		{name: "misspelled", values: `{"name":"{space.rot}"}`, token: "{space.rot}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, "")
			subj.Seed = []session.Action{{ID: "sample.make", Values: json.RawMessage(tt.values), Origin: session.OriginUser}}
			err := offon.OffOn(ctx, sess, subj)
			require.ErrorIs(t, err, space.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestSeedRefusesUnboundFolderTokens(t *testing.T) {
	tests := []struct {
		name  string
		token string
		prior []session.Action
	}{
		{name: "before the first seed", token: "{folder.id}"},
		{name: "folder without a thread", token: "{folder.thread}", prior: []session.Action{{ID: "sample.noop", Origin: session.OriginUser}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, "")
			subj.Seed = append(tt.prior, session.Action{ID: "sample.make", Values: json.RawMessage(`{"name":"` + tt.token + `"}`), Origin: session.OriginUser})
			err := offon.OffOn(ctx, sess, subj)
			require.ErrorIs(t, err, space.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestSeedResolvesFolderIDInFolderField(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser},
		{ID: "sample.noop", FolderID: "{folder.id}", Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
}

func TestSeedRefusesUnboundFolderField(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.noop", FolderID: "{folder.id}", Origin: session.OriginUser}}
	err := offon.OffOn(ctx, sess, subj)
	require.ErrorIs(t, err, space.ErrUnknownToken)
	require.ErrorContains(t, err, "{folder.id}")
}

func TestResolveCall(t *testing.T) {
	bound := map[string]string{"{space.id}": "s1", "{thread.id}": "t1"}
	base := session.Action{ID: "a", FolderID: "f0", ThreadID: "t0"}
	tests := []struct {
		name    string
		call    session.Action
		want    session.Action
		wantErr error
	}{
		{name: "an empty call keeps the action", want: base},
		{
			name: "declared fields replace the action's",
			call: session.Action{Values: json.RawMessage(`{"name":"{space.id}"}`), FolderID: "f1", ThreadID: "{thread.id}"},
			want: session.Action{ID: "a", Values: json.RawMessage(`{"name":"s1"}`), FolderID: "f1", ThreadID: "t1"},
		},
		{name: "an unbound token", call: session.Action{FolderID: "{folder.id}"}, wantErr: space.ErrUnknownToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := space.ResolveCall(base, tt.call, bound)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, resolved)
		})
	}
}
