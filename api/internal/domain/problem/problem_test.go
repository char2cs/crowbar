package problem_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxmodels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCodeOf_FindsTheFirstCodedErrorInTheChain(t *testing.T) {
	err := fmt.Errorf("x: %w", problem.New(problem.Conflict, "held"))

	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
}

func TestCodeOf_SentinelIdentityIsKept(t *testing.T) {
	require.ErrorIs(t, fmt.Errorf("load: %w", problem.ErrNotFound), problem.ErrNotFound)
	assert.NotErrorIs(t, problem.New(problem.NotFound, "a"), problem.ErrNotFound)
}

func TestOf_MessageDropsTheContextAboveTheCodedError(t *testing.T) {
	got := problem.Of(fmt.Errorf("import: create: %w", problem.New(problem.Conflict, "held")))

	assert.Equal(t, problem.Problem{Code: problem.Conflict, Message: "held"}, got)
}

func TestOf_MessageKeepsWhatAWrapSaysAfterTheCode(t *testing.T) {
	err := fmt.Errorf("chat: answer: %w", fmt.Errorf("%w: this prompt is no longer pending", problem.ErrConflict))

	assert.Equal(t, "conflict: this prompt is no longer pending", problem.Of(err).Message)
}

func TestOf_ABareCategoryIsToldByTheWrapThatDeclaredIt(t *testing.T) {
	declared := fmt.Errorf("agent: chat deleted: %w", problem.ErrNotFound)

	assert.Equal(t, "agent: chat deleted: not found", problem.Of(fmt.Errorf("send: load: %w", declared)).Message)
}

func TestOf_ABareForeignSentinelIsToldByTheWrapThatDeclaredIt(t *testing.T) {
	declared := fmt.Errorf("delete review message: cannot delete root comment: %w", asynxmodels.ErrValidation)

	got := problem.Of(fmt.Errorf("review thread: %w", declared))

	assert.Equal(t, problem.Unprocessable, got.Code)
	assert.Equal(t, declared.Error(), got.Message)
}

func TestOf_ACodedErrorSaysItsMessageThenWhatItsCauseSays(t *testing.T) {
	err := &problem.Error{Code: problem.ChatBusy, Message: "chat is busy", Err: fmt.Errorf("runner: %w", errors.New("turn t1 runs"))}

	assert.Equal(t, "chat is busy: runner: turn t1 runs", problem.Of(fmt.Errorf("send: %w", err)).Message)
}

func TestOf_ACodedErrorOverABareCategorySaysOnlyItsMessage(t *testing.T) {
	err := &problem.Error{Code: problem.ChatBusy, Message: "chat is busy", Err: problem.ErrConflict}

	assert.Equal(t, "chat is busy", problem.Of(fmt.Errorf("send: %w", err)).Message)
}

type toolErr struct{}

func (toolErr) Error() string  { return "push: exit 128: fatal: gone" }
func (toolErr) Detail() string { return "fatal: gone" }

func TestOf_MessageCarriesTheToolsOutputUnderACode(t *testing.T) {
	coded := fmt.Errorf("%w: %w", problem.New(problem.InvalidArgument, "git: no_remote"), toolErr{})

	got := problem.Of(fmt.Errorf("git: mutate: %w", coded))

	assert.Equal(t, problem.Problem{Code: problem.InvalidArgument, Message: "git: no_remote: fatal: gone"}, got)
}

func TestOf_ACodeJoinedToItsCauseSaysBoth(t *testing.T) {
	cause := fmt.Errorf("parse %q: %w", "(", errors.New("missing closing )"))
	err := fmt.Errorf("search: %w", fmt.Errorf("%w: %w", problem.New(problem.InvalidArgument, "invalid search pattern"), cause))

	assert.Equal(t, `invalid search pattern: parse "(": missing closing )`, problem.Of(err).Message)
}

func TestOf_AnUncodedToolFailureIsItsOutput(t *testing.T) {
	got := problem.Of(fmt.Errorf("import chat: create child: worktree checkout: %w", toolErr{}))

	assert.Equal(t, problem.Problem{Code: problem.Internal, Message: "fatal: gone"}, got)
}

func TestOf_AMissingPathNamesThePath(t *testing.T) {
	_, statErr := os.Stat(filepath.Join(t.TempDir(), "missing"))
	err := fmt.Errorf("import: resolve path: %w", statErr)

	got := problem.Of(err)

	assert.Equal(t, problem.NotFound, got.Code)
	assert.Equal(t, err.Error(), got.Message)
}

func TestOf_AnUncodedFailureKeepsWhatItsWrapsFormatted(t *testing.T) {
	exitErr := exec.CommandContext(t.Context(), os.Args[0], "-test.no-such-flag").Run()
	var exit *exec.ExitError
	require.ErrorAs(t, exitErr, &exit)
	err := fmt.Errorf("pr create: %w",
		fmt.Errorf("gh %s: stderr=%q: %w", "pr", "GraphQL: A pull request already exists", exitErr))

	got := problem.Of(err)

	assert.Equal(t, problem.Internal, got.Code)
	assert.Contains(t, got.Message, "GraphQL: A pull request already exists")
}

func TestOf_AnEmptyMessageIsAnInternalError(t *testing.T) {
	assert.Equal(t, "internal error", problem.Of(errors.New(" ")).Message)
}

func TestOf_NilIsAnInternalError(t *testing.T) {
	assert.Equal(t, problem.Problem{Code: problem.Internal, Message: "internal error"}, problem.Of(nil))
}

func TestDataOf_ReturnsTheCodedErrorsData(t *testing.T) {
	coded := &problem.Error{Code: problem.Conflict, Message: "held", Data: map[string]any{"who": "a"}}

	assert.Equal(t, map[string]any{"who": "a"}, problem.DataOf(fmt.Errorf("x: %w", coded)))
	assert.Nil(t, problem.DataOf(problem.ErrConflict))
	assert.Nil(t, problem.DataOf(nil))
}

func TestCodeOf_NilAndPlainErrorsAreInternal(t *testing.T) {
	assert.Equal(t, problem.Internal, problem.CodeOf(nil))
	assert.Equal(t, problem.Internal, problem.CodeOf(errors.New("boom")))
}

func TestCodeOf_PriorityMatchesStatusGo(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want problem.Code
	}{
		{"not found beats invalid", fmt.Errorf("%w: %w", problem.ErrInvalidArgument, fs.ErrNotExist), problem.NotFound},
		{"invalid beats conflict", fmt.Errorf("%w: %w", problem.ErrConflict, problem.ErrInvalidArgument), problem.InvalidArgument},
		{"unprocessable beats conflict", fmt.Errorf("%w: %w", problem.ErrConflict, problem.ErrUnprocessable), problem.Unprocessable},
		{"failed dependency beats bad gateway", fmt.Errorf("%w: %w", problem.ErrBadGateway, problem.ErrFailedDependency), problem.FailedDependency},
		{"unavailable beats conflict", fmt.Errorf("%w: %w", problem.ErrConflict, problem.ErrUnavailable), problem.Unavailable},
		{"a joined chain counts every branch", errors.Join(errors.New("a"), problem.ErrNotFound), problem.NotFound},
		{"a coded error ranks above an uncoded wrap", fmt.Errorf("%w: %w", errors.New("x"), problem.ErrTimeout), problem.Timeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, problem.CodeOf(tc.err))
		})
	}
}

func TestCodeOf_AWrappedCategoryStillMatches(t *testing.T) {
	busy := &problem.Error{Code: problem.ChatBusy, Message: "agent: chat is busy", Err: problem.ErrConflict}

	require.ErrorIs(t, busy, problem.ErrConflict)
	assert.Equal(t, problem.ChatBusy, problem.CodeOf(fmt.Errorf("submit: %w", busy)))
	assert.Equal(t, "agent: chat is busy: conflict", busy.Error())
}

func TestCodeOf_ASpecificCodeBeatsASameRankCategory(t *testing.T) {
	busy := &problem.Error{Code: problem.ChatBusy, Message: "agent: chat is busy", Err: problem.ErrConflict}

	assert.Equal(t, problem.ChatBusy, problem.CodeOf(fmt.Errorf("%w: %w", problem.ErrConflict, busy)))
	assert.Equal(t, problem.ChatBusy, problem.CodeOf(fmt.Errorf("%w: %w", fs.ErrExist, busy)))
	assert.Equal(t, problem.NotFound, problem.CodeOf(fmt.Errorf("%w: %w", busy, problem.ErrNotFound)))
}

func TestOf_NamesTheExtensionTheCodedErrorBlames(t *testing.T) {
	cases := []struct {
		name string
		data any
		want string
	}{
		{name: "named", data: map[string]any{problem.ExtensionDataKey: "git"}, want: "git"},
		{name: "other data", data: map[string]any{"who": "a"}},
		{name: "not a map", data: "git"},
		{name: "no data"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			coded := &problem.Error{Code: problem.NeedsApproval, Message: "needs approval", Data: tc.data}

			got := problem.Of(fmt.Errorf("thread: create: %w", coded))

			assert.Equal(t, problem.Problem{Code: problem.NeedsApproval, Message: "needs approval", Extension: tc.want}, got)
		})
	}
}
