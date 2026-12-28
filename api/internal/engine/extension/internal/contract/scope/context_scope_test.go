package scope_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

func TestMigratingKnowsOnlyTheMigrateCall(t *testing.T) {
	cases := []struct {
		kind string
		name string
		want bool
	}{
		{kind: event.OriginKindEvent, name: scope.MigrateOrigin, want: true},
		{kind: event.OriginKindEvent, name: "space.opened"},
		{kind: event.OriginKindUser},
	}
	for _, tt := range cases {
		t.Run(tt.kind+tt.name, func(t *testing.T) {
			origin, err := event.NewOrigin(tt.kind, tt.name)
			require.NoError(t, err)

			require.Equal(t, tt.want, scope.Migrating(origin))
		})
	}
}

func TestAScopeNamesWhereItIs(t *testing.T) {
	cases := []struct {
		name  string
		scope scope.ContextScope
		want  string
	}{
		{name: "a folder", scope: scope.ContextScope{SpaceID: "s1", SpaceRoot: "/one", Cwd: "/one/repo"}, want: "/one/repo"},
		{name: "a space", scope: scope.ContextScope{SpaceID: "s1", SpaceRoot: "/one"}, want: "/one"},
		{name: "a space without a root", scope: scope.ContextScope{SpaceID: "s1"}, want: "s1"},
		{name: "a thread", scope: scope.ContextScope{SpaceRoot: "/one", ThreadID: "t1"}, want: "/one (thread t1)"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.scope.Place())
		})
	}
}
