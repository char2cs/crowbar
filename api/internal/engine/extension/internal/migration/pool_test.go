package migration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

var errRun = errors.New("run failed")

func TestMigrationPool_Exclusive(t *testing.T) {
	tests := []struct {
		name    string
		runErr  error
		wantRan bool
	}{
		{name: "the run happens while the pool is sealed", wantRan: true},
		{name: "the run error is returned", runErr: errRun, wantRan: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ran := false
			exclusive := migration.MigrationPool{Instances: pool.New(nil, nil, nil)}

			err := exclusive.Exclusive(t.Context(), "demo", func(_ context.Context) error {
				ran = true
				return tc.runErr
			})

			require.ErrorIs(t, err, tc.runErr)
			require.Equal(t, tc.wantRan, ran)
		})
	}
}
