package space_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/rerun"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

func TestSeedSurfacesRefusedAction(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.refused", Origin: session.OriginUser}}
	require.Error(t, offon.OffOn(ctx, sess, subj))
}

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
			ctx, sess, subj := fixture.Subject(t, "")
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
			ctx, sess, subj := fixture.Subject(t, "")
			subj.Seed = []session.Action{{ID: "sample.make", Values: json.RawMessage(tt.values), Origin: session.OriginUser}}
			err := offon.OffOn(ctx, sess, subj)
			require.ErrorIs(t, err, space.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestSeedCreatesRepos(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Repos = []string{"alpha", "nested/beta"}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	state := model.ReadState(t, sess)
	root := state.Roots[state.Spaces[0]]
	for _, repo := range subj.Repos {
		out, err := exec.CommandContext(ctx, "git", "-C", filepath.Join(root, repo), "rev-list", "--count", "HEAD").Output()
		require.NoError(t, err)
		require.Equal(t, "1\n", string(out))
	}
}

func TestSeedRefusesEscapingRepo(t *testing.T) {
	for _, repo := range []string{"../outside", "/abs/path", "a/../../out"} {
		t.Run(repo, func(t *testing.T) {
			ctx, sess, subj := fixture.Subject(t, "")
			subj.Repos = []string{repo}
			require.ErrorIs(t, offon.OffOn(ctx, sess, subj), space.ErrRepoEscape)
		})
	}
}

func TestSeedRebindsFolderID(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.id}"}`), Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	require.Contains(t, model.OwnerKeys(model.ReadState(t, sess)), "board-f2")
}

func TestSeedSubmitsFooterThroughThreadCreate(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.submit", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser, Footer: true},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.thread}"}`), Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	require.Contains(t, model.OwnerKeys(model.ReadState(t, sess)), "board-first")
}

func TestSeedRefusesFooterThatIsNotASubmit(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.make", Origin: session.OriginUser, Footer: true}}
	require.Error(t, offon.OffOn(ctx, sess, subj))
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
			ctx, sess, subj := fixture.Subject(t, "")
			subj.Seed = append(tt.prior, session.Action{ID: "sample.make", Values: json.RawMessage(`{"name":"` + tt.token + `"}`), Origin: session.OriginUser})
			err := offon.OffOn(ctx, sess, subj)
			require.ErrorIs(t, err, space.ErrUnknownToken)
			require.ErrorContains(t, err, tt.token)
		})
	}
}

func TestBundledSubject(t *testing.T) {
	bundled := fixture.SamplePackage(t, "1.0.0")
	tests := []struct {
		name    string
		offered string
		wantErr []string
	}{
		{name: "same version and digest", offered: bundled},
		{name: "other version", offered: fixture.SamplePackage(t, "1.1.0"), wantErr: []string{"installed version 1.0.0", "package version 1.1.0"}},
		{name: "other digest", offered: fixture.StoragePackage(t, "1.0.0", 1), wantErr: []string{"installed version 1.0.0", "package version 1.0.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fixture.Subject(t, model.BundledBug+bundled)
			subj.ID, subj.Package, subj.Version, subj.Actions = "git", tt.offered, world.PackageVersion(t, tt.offered), nil
			world.RequireBundledOutcome(t, rerun.Rerun(ctx, sess, subj), tt.wantErr)
		})
	}
}

func TestSeedResolvesFolderIDInFolderField(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser},
		{ID: "sample.noop", FolderID: "{folder.id}", Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
}

func TestSeedRefusesUnboundFolderField(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.noop", FolderID: "{folder.id}", Origin: session.OriginUser}}
	err := offon.OffOn(ctx, sess, subj)
	require.ErrorIs(t, err, space.ErrUnknownToken)
	require.ErrorContains(t, err, "{folder.id}")
}
