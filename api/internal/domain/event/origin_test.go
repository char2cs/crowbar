package event_test

import (
	"testing"

	domainevent "github.com/char2cs/crowbar/api/internal/domain/event"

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
		{"user", domainevent.OriginKindUser, "", true},
		{"agent", domainevent.OriginKindAgent, "claude", false},
		{"event", domainevent.OriginKindEvent, "fs.changed", false},
		{"page", domainevent.OriginKindPage, "review", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domainevent.NewOrigin(tc.kind, tc.argument)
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
		{"user with name", domainevent.OriginKindUser, "x"},
		{"agent without name", domainevent.OriginKindAgent, ""},
		{"event without name", domainevent.OriginKindEvent, ""},
		{"page without name", domainevent.OriginKindPage, ""},
		{"unknown kind", "cron", "x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domainevent.NewOrigin(tc.kind, tc.argument)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestOrigin_Equal(t *testing.T) {
	agent, err := domainevent.NewOrigin(domainevent.OriginKindAgent, "claude")
	require.NoError(t, err)
	otherAgent, err := domainevent.NewOrigin(domainevent.OriginKindAgent, "codex")
	require.NoError(t, err)
	event, err := domainevent.NewOrigin(domainevent.OriginKindEvent, "claude")
	require.NoError(t, err)

	tests := []struct {
		name  string
		left  domainevent.Origin
		right domainevent.Origin
		want  bool
	}{
		{"user with user", domainevent.UserOrigin(), domainevent.UserOrigin(), true},
		{"same agent", agent, agent, true},
		{"different provider", agent, otherAgent, false},
		{"same name, different kind", agent, event, false},
		{"user with agent", domainevent.UserOrigin(), agent, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.left.Equal(tc.right))
		})
	}
}
