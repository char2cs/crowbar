package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestScopeKind_OnlyProjectsNeedsNoKey(t *testing.T) {
	cases := []struct {
		kind  event.ScopeKind
		keyed bool
	}{
		{event.KindProjects, false},
		{event.KindChat, true},
		{event.KindWs, true},
		{event.KindGit, true},
		{event.KindFiles, true},
		{event.KindLsp, true},
		{event.KindDoc, true},
		{event.KindForge, true},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			_, withKeyErr := event.ParseScope(string(tc.kind) + ":k")
			_, bareErr := event.ParseScope(string(tc.kind))
			assert.Equal(t, tc.keyed, withKeyErr == nil)
			assert.Equal(t, !tc.keyed, bareErr == nil)
		})
	}
}
