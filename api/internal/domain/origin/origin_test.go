package origin_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewOrigin(t *testing.T) {
	tests := []struct {
		name     string
		kind     string
		argument string
		wantUser bool
	}{
		{"user", origin.OriginKindUser, "", true},
		{"agent", origin.OriginKindAgent, "claude", false},
		{"event", origin.OriginKindEvent, "fs.changed", false},
		{"page", origin.OriginKindPage, "review", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := origin.NewOrigin(tc.kind, tc.argument)
			require.NoError(t, err)
			assert.Equal(t, tc.kind, got.Kind())
			assert.Equal(t, tc.argument, got.Name())
			assert.Equal(t, tc.wantUser, got.IsUser())
		})
	}
}

func TestNewOrigin_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		kind     string
		argument string
	}{
		{"user with name", origin.OriginKindUser, "x"},
		{"agent without name", origin.OriginKindAgent, ""},
		{"event without name", origin.OriginKindEvent, ""},
		{"page without name", origin.OriginKindPage, ""},
		{"unknown kind", "cron", "x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := origin.NewOrigin(tc.kind, tc.argument)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestOrigin_Equal(t *testing.T) {
	agent, err := origin.NewOrigin(origin.OriginKindAgent, "claude")
	require.NoError(t, err)
	otherAgent, err := origin.NewOrigin(origin.OriginKindAgent, "codex")
	require.NoError(t, err)
	event, err := origin.NewOrigin(origin.OriginKindEvent, "claude")
	require.NoError(t, err)

	tests := []struct {
		name  string
		left  origin.Origin
		right origin.Origin
		want  bool
	}{
		{"user with user", origin.UserOrigin(), origin.UserOrigin(), true},
		{"same agent", agent, agent, true},
		{"different provider", agent, otherAgent, false},
		{"same name, different kind", agent, event, false},
		{"user with agent", origin.UserOrigin(), agent, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.left.Equal(tc.right))
		})
	}
}
