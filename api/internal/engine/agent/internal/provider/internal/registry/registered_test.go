package registry_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	malformedDescriptor  = "id: x\nruntime: {\n"
	incompleteDescriptor = "id: claude\nspawn: {cmd: \"true\", interactive_required: true}\n"
)

func renamedClaude(
	t *testing.T,
	id string,
) []byte {
	t.Helper()
	source, ok := descriptor.New("").EmbeddedSource("claude")
	require.True(t, ok)
	return []byte(strings.Replace(string(source.Raw), "id: claude", "id: "+id, 1))
}

func writeOverride(
	t *testing.T,
	home string,
	id string,
	raw string,
) {
	t.Helper()
	dir := filepath.Join(home, "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(raw), 0o600))
}

func TestDescriptorsInstall_WritesTheDescriptorPrivately(t *testing.T) {
	tests := []string{"mine", "my-2_x"}
	for _, id := range tests {
		t.Run(id, func(t *testing.T) {
			home := t.TempDir()

			got, err := registry.NewDescriptors(descriptor.New(home)).Install(t.Context(), renamedClaude(t, id))

			require.NoError(t, err)
			require.Equal(t, id, got)
			info, statErr := os.Stat(filepath.Join(home, "descriptors", id+".yaml"))
			require.NoError(t, statErr)
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		})
	}
}

func TestDescriptorsInstall_Rejects(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		raw      string
		wantCode problem.Code
	}{
		{name: "duplicate of a shipped id", id: "claude", wantCode: problem.InvalidArgument},
		{name: "uppercase id", id: "Mine", wantCode: problem.Unprocessable},
		{name: "leading digit", id: "1mine", wantCode: problem.Unprocessable},
		{name: "malformed", id: "x", raw: malformedDescriptor, wantCode: problem.Unprocessable},
		{name: "incomplete descriptor of a shipped id", id: "claude", raw: incompleteDescriptor, wantCode: problem.Unprocessable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			raw := rawFor(t, tt.raw, tt.id)

			_, err := registry.NewDescriptors(descriptor.New(home)).Install(t.Context(), raw)

			require.Equal(t, tt.wantCode, testutil.CodeOf(err))
			require.NoFileExists(t, filepath.Join(home, "descriptors", tt.id+".yaml"))
		})
	}
}

func rawFor(
	t *testing.T,
	raw string,
	id string,
) []byte {
	t.Helper()
	if raw != "" {
		return []byte(raw)
	}
	return renamedClaude(t, id)
}

func TestDescriptorsInstall_RejectsASecondInstallOfTheSameID(t *testing.T) {
	descriptors := registry.NewDescriptors(descriptor.New(t.TempDir()))
	raw := renamedClaude(t, "mine")
	_, err := descriptors.Install(t.Context(), raw)
	require.NoError(t, err)

	_, err = descriptors.Install(t.Context(), raw)

	require.ErrorIs(t, err, registry.ErrExists)
}

func TestDescriptorsInstall_NeedsAHome(t *testing.T) {
	_, err := registry.NewDescriptors(descriptor.New("")).Install(t.Context(), renamedClaude(t, "mine"))

	require.Equal(t, problem.Unprocessable, testutil.CodeOf(err))
}

func TestDescriptorsReports_IncludeInstalledDescriptors(t *testing.T) {
	descriptors := registry.NewDescriptors(descriptor.New(t.TempDir()))
	_, err := descriptors.Install(t.Context(), renamedClaude(t, "mine"))
	require.NoError(t, err)

	reports, err := descriptors.Reports(t.Context())

	require.NoError(t, err)
	var ids []string
	for _, report := range reports {
		ids = append(ids, report.ID)
	}
	require.Contains(t, ids, "mine")
	require.Contains(t, ids, "claude")
}

func TestDescriptorsBlocked(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		wantBlocked bool
	}{
		{name: "a broken override of a shipped descriptor falls back", id: "claude"},
		{name: "a broken custom descriptor is blocked", id: "custom", wantBlocked: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			writeOverride(t, home, tt.id, "id: "+tt.id+"\nruntime: [unterminated\n")

			blocked, err := registry.NewDescriptors(descriptor.New(home)).Blocked(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantBlocked, blocked[tt.id] != nil)
		})
	}
}

func TestDescriptorsBlocked_NamesTheFirstError(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "custom", "id: custom\nruntime: [unterminated\n")

	blocked, err := registry.NewDescriptors(descriptor.New(home)).Blocked(t.Context())

	require.NoError(t, err)
	require.ErrorIs(t, blocked["custom"], registry.ErrBlocked)
	require.ErrorContains(t, blocked["custom"], "line ")
}

func TestDescriptorsRequire(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", "id: claude\nruntime: [unterminated\n")
	writeOverride(t, home, "broken", "id: broken\nruntime: [unterminated\n")
	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "shipped", id: "codex"},
		{name: "a broken override of a shipped descriptor falls back", id: "claude"},
		{name: "a broken custom descriptor", id: "broken", wantErr: registry.ErrBlocked},
		{name: "unknown", id: "gone", wantErr: descriptor.ErrUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.NewDescriptors(descriptor.New(home)).Require(t.Context(), tt.id)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

type usage struct {
	answers   []bool
	forgotten []string
	forgetErr error
	awaitErr  error
}

func (u *usage) inUse(
	context.Context,
	string,
) (
	bool,
	error,
) {
	if len(u.answers) == 0 {
		return false, u.awaitErr
	}
	answer := u.answers[0]
	u.answers = u.answers[1:]
	return answer, nil
}

func (u *usage) forget(
	_ context.Context,
	id string,
) error {
	u.forgotten = append(u.forgotten, id)
	return u.forgetErr
}

func descriptorFiles(
	t *testing.T,
	home string,
) (names []string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "descriptors"))
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestDescriptorsRemove_DeletesACustomDescriptorAndForgetsIt(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "healthy"},
		{name: "blocked by errors", raw: "id: mine\nspawn: {cmd: mine}\n"},
		{name: "malformed", raw: "id: mine\nruntime: [unterminated\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			writeOverride(t, home, "mine", string(rawFor(t, tt.raw, "mine")))
			writeOverride(t, home, "other", string(renamedClaude(t, "other")))
			descriptors := registry.NewDescriptors(descriptor.New(home))
			used := &usage{}

			err := descriptors.Remove(t.Context(), "mine", used.inUse, used.forget)

			require.NoError(t, err)
			require.Equal(t, []string{"other.yaml"}, descriptorFiles(t, home))
			require.Equal(t, []string{"mine"}, used.forgotten)
			require.ErrorIs(t, descriptors.Remove(t.Context(), "mine", used.inUse, used.forget), registry.ErrMissing)
			_, err = descriptors.Install(t.Context(), renamedClaude(t, "mine"))
			require.NoError(t, err)
		})
	}
}

func TestDescriptorsRemove_TakesALinkAwayAndKeepsWhatItPointsTo(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(t.TempDir(), "kept.yaml")
	require.NoError(t, os.WriteFile(target, renamedClaude(t, "mine"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(home, "descriptors"), 0o750))
	require.NoError(t, os.Symlink(target, filepath.Join(home, "descriptors", "mine.yaml")))
	used := &usage{}

	err := registry.NewDescriptors(descriptor.New(home)).Remove(t.Context(), "mine", used.inUse, used.forget)

	require.NoError(t, err)
	require.Empty(t, descriptorFiles(t, home))
	require.FileExists(t, target)
}

func TestDescriptorsRemove_Refuses(t *testing.T) {
	forgetFailed := errors.New("store down")
	tests := []struct {
		name        string
		id          string
		used        *usage
		wantErr     error
		wantProblem problem.Problem
	}{
		{
			name: "unknown", id: "nope", used: &usage{}, wantErr: registry.ErrMissing,
			wantProblem: problem.Problem{Code: problem.NotFound, Message: "There is no agent with this id."},
		},
		{
			name: "shipped", id: "codex", used: &usage{}, wantErr: registry.ErrShipped,
			wantProblem: problem.Problem{Code: problem.Forbidden, Message: "This agent comes with Crowbar. It can be turned off, not removed."},
		},
		{
			name: "shipped with a user override and running", id: "claude", used: &usage{answers: []bool{true}}, wantErr: registry.ErrShipped,
			wantProblem: problem.Problem{Code: problem.Forbidden, Message: "This agent comes with Crowbar. It can be turned off, not removed."},
		},
		{
			name: "in use", id: "mine", used: &usage{answers: []bool{true}}, wantErr: registry.ErrInUse,
			wantProblem: problem.Problem{Code: problem.Conflict, Message: "This agent has running chats. Stop them, then remove it."},
		},
		{
			name: "a chat that starts while the descriptor is taken away", id: "mine", used: &usage{answers: []bool{false, true}}, wantErr: registry.ErrInUse,
			wantProblem: problem.Problem{Code: problem.Conflict, Message: "This agent has running chats. Stop them, then remove it."},
		},
		{
			name: "the caller leaves before its chats stopped", id: "mine", used: &usage{awaitErr: context.Canceled}, wantErr: context.Canceled,
			wantProblem: problem.Problem{Code: problem.Internal, Message: "agent: remove descriptor \"mine\": wait for its chats to stop: context canceled"},
		},
		{
			name: "its settings cannot be forgotten", id: "mine", used: &usage{forgetErr: forgetFailed}, wantErr: forgetFailed,
			wantProblem: problem.Problem{Code: problem.Internal, Message: "agent: remove descriptor \"mine\": store down"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			writeOverride(t, home, "claude", string(renamedClaude(t, "claude")))
			writeOverride(t, home, "mine", string(renamedClaude(t, "mine")))

			err := registry.NewDescriptors(descriptor.New(home)).Remove(t.Context(), tt.id, tt.used.inUse, tt.used.forget)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantProblem, problem.Of(err))
			require.Equal(t, []string{"claude.yaml", "mine.yaml"}, descriptorFiles(t, home))
		})
	}
}

func TestDescriptorsRemove_ValidatesTheIDAsInstallDoes(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "Odd", string(renamedClaude(t, "Odd")))
	used := &usage{}
	for _, id := range []string{"", "Odd", "1mine", "../mine", "a/b"} {
		err := registry.NewDescriptors(descriptor.New(home)).Remove(t.Context(), id, used.inUse, used.forget)

		require.Equal(t, problem.Unprocessable, testutil.CodeOf(err), id)
	}
	require.Equal(t, []string{"Odd.yaml"}, descriptorFiles(t, home))
	require.Empty(t, used.forgotten)
}

func TestDescriptorsRemove_WithoutAHomeThereIsNothingToRemove(t *testing.T) {
	used := &usage{}

	err := registry.NewDescriptors(descriptor.New("")).Remove(t.Context(), "mine", used.inUse, used.forget)

	require.ErrorIs(t, err, registry.ErrMissing)
}
