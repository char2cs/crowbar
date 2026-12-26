package edit_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/edit"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestEdits(t *testing.T) {
	t.Parallel()

	rename := func(id string) func(edit.Edit) error {
		return func(usecase edit.Edit) error {
			return usecase.Rename(t.Context(), id, "title", "user")
		}
	}
	level := func(id string) func(edit.Edit) error {
		return func(usecase edit.Edit) error {
			return usecase.SetPermissionLevel(t.Context(), id, "trusted")
		}
	}
	selection := func(id string) func(edit.Edit) error {
		return func(usecase edit.Edit) error {
			return usecase.SetSelection(t.Context(), id, "opus", "high")
		}
	}
	runErrCases(t, []errCase{
		{Name: "rename", Run: rename("t1"), Calls: []string{"rename t1 title user"}},
		{Name: "rename without id", Run: rename(""), Fail: threadargument.ErrThreadRequired},
		{Name: "permission level", Run: level("t1"), Calls: []string{"level t1 trusted"}},
		{Name: "permission level without id", Run: level(""), Fail: threadargument.ErrThreadRequired},
		{Name: "selection", Run: selection("t1"), Calls: []string{"selection t1 opus high"}},
		{Name: "selection without id", Run: selection(""), Fail: threadargument.ErrThreadRequired},
	})
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err   error
	Calls []string
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	return f.record("rename %s %s %s", id, title, source)
}

func (f *fakeEngine) SetPermissionLevel(
	_ context.Context,
	id string,
	level string,
) error {
	return f.record("level %s %s", id, level)
}

func (f *fakeEngine) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	return f.record("selection %s %s %s", id, model, effort)
}

func newService(
	fake *fakeEngine,
) edit.Edit {
	return edit.New(fake)
}

type errCase struct {
	Name  string
	Run   func(edit.Edit) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
