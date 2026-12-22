package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func noPlan(
	context.Context,
	step.Env,
) (
	change.Plan,
	error,
) {
	return change.Plan{}, nil
}

func TestNewCatalog(t *testing.T) {
	cases := []struct {
		name      string
		steps     []step.Step
		wantKnown int
		wantErr   string
	}{
		{name: "no steps"},
		{
			name:      "a bump chain",
			steps:     []step.Step{{Number: 1, Name: "a", Phase: step.PreOpen, From: 0, To: 1, Plan: noPlan}},
			wantKnown: 1,
		},
		{
			name:    "a number used twice",
			steps:   []step.Step{{Number: 1, Name: "a", Phase: step.PreOpen, Plan: noPlan}, {Number: 1, Name: "b", Phase: step.PreOpen, Plan: noPlan}},
			wantErr: "duplicate step number",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cat, err := migrate.NewCatalog(tc.steps...)

			requireCatalog(t, tc.wantErr, tc.wantKnown, cat, err)
		})
	}
}

func requireCatalog(
	t *testing.T,
	wantErr string,
	wantKnown int,
	cat *catalog.Catalog,
	err error,
) {
	t.Helper()
	if wantErr != "" {
		require.ErrorContains(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, wantKnown, cat.Known())
}
