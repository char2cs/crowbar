package migration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLegacySteps_FormAValidCatalogInOrder(t *testing.T) {
	cat, err := migrate.NewCatalog(legacySteps()...)

	require.NoError(t, err)
	assert.Equal(t, 1, cat.Known())
}

func TestLegacyStep_PlansAnAdoptedMarkerAsItsDeletion(t *testing.T) {
	tests := []struct {
		name    string
		markers []string
		want    migrate.ActionKind
	}{
		{name: "marker present", markers: []string{"state/upgrades/chat-types"}, want: migrate.Delete},
		{name: "marker absent", want: migrate.Convert},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertChatTypesPlan(t, tt.markers, tt.want)
		})
	}
}

func assertChatTypesPlan(
	t *testing.T,
	markers []string,
	want migrate.ActionKind,
) {
	t.Helper()
	h := testutil.FixtureHome(t)
	for _, rel := range markers {
		testutil.WriteFile(t, h, rel, "")
	}
	step := legacyStep(StepChatTypes, migrate.PostOpen, legacyLayout, rewrites("chats"))

	plan, err := step.Plan(context.Background(), migrate.Env{Home: h, Earlier: migrate.Marks{}})

	require.NoError(t, err)
	require.Len(t, plan.Actions, 1)
	assert.Equal(t, want, plan.Actions[0].Kind)
}
