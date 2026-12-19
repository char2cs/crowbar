package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.PlacementTree = (*agent.Tree)(nil)

func TestThreadTree_Subtree(t *testing.T) {
	tests := []struct {
		name   string
		thread string
		want   []string
	}{
		{"a thread with a sub-thread", "t1", []string{"t1", "t2"}},
		{"a leaf thread", "t2", []string{"t2"}},
		{"a thread nobody placed", "ghost", []string{"ghost"}},
	}
	tree := agent.NewTree(fixture.Seeded(t))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tree.Subtree(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadTree_Ancestors(t *testing.T) {
	tests := []struct {
		name   string
		thread string
		want   []string
	}{
		{"a sub-thread", "t2", []string{"t1"}},
		{"a top-level thread", "t1", nil},
		{"a thread nobody placed", "ghost", nil},
	}
	tree := agent.NewTree(fixture.Seeded(t))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tree.Ancestors(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
