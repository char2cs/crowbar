package operation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestKind_String(t *testing.T) {
	tests := []struct {
		name string
		kind operation.Kind
		want string
	}{
		{"thread create", operation.ThreadCreate, "thread.create"},
		{"extension kind", operation.Kind("git.worktree-add"), "git.worktree-add"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.kind.String())
		})
	}
}
