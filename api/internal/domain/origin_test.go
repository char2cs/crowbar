package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNewOrigin(t *testing.T) {
	tests := []struct {
		name     string
		kind     string
		argument string
		wantUser bool
	}{
		{"user", domain.OriginKindUser, "", true},
		{"agent", domain.OriginKindAgent, "claude", false},
		{"event", domain.OriginKindEvent, "fs.changed", false},
		{"page", domain.OriginKindPage, "review", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewOrigin(tc.kind, tc.argument)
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
		{"user with name", domain.OriginKindUser, "x"},
		{"agent without name", domain.OriginKindAgent, ""},
		{"event without name", domain.OriginKindEvent, ""},
		{"page without name", domain.OriginKindPage, ""},
		{"unknown kind", "cron", "x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domain.NewOrigin(tc.kind, tc.argument)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestOrigin_Equal(t *testing.T) {
	agent, err := domain.NewOrigin(domain.OriginKindAgent, "claude")
	require.NoError(t, err)
	otherAgent, err := domain.NewOrigin(domain.OriginKindAgent, "codex")
	require.NoError(t, err)
	event, err := domain.NewOrigin(domain.OriginKindEvent, "claude")
	require.NoError(t, err)

	tests := []struct {
		name  string
		left  domain.Origin
		right domain.Origin
		want  bool
	}{
		{"user with user", domain.UserOrigin(), domain.UserOrigin(), true},
		{"same agent", agent, agent, true},
		{"different provider", agent, otherAgent, false},
		{"same name, different kind", agent, event, false},
		{"user with agent", domain.UserOrigin(), agent, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.left.Equal(tc.right))
		})
	}
}
