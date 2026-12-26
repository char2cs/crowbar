package safepath_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func TestSafepathErrors_ProblemCodes(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want problem.Code
	}{
		{name: "escape", err: safepath.ErrPathEscapesWorkspace, want: problem.InvalidArgument},
		{name: "not absolute", err: safepath.ErrNotAbsolute, want: problem.InvalidArgument},
		{name: "dangling symlink", err: safepath.ErrDanglingSymlink, want: problem.InvalidArgument},
		{name: "too large", err: safepath.ErrFileTooLarge, want: problem.TooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := fmt.Errorf("context: %w", tc.err)
			assert.Equal(t, tc.want, problem.CodeOf(wrapped))
			require.ErrorIs(t, wrapped, tc.err)
		})
	}
}
