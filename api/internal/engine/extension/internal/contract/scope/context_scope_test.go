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
