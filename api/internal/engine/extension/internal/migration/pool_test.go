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

type exclusiveCase struct {
	name    string
	runErr  error
	wantRan bool
}

func TestPool_Exclusive(t *testing.T) {
	tests := []exclusiveCase{
		{name: "the run happens while the pool is sealed", wantRan: true},
		{name: "the run error is returned", runErr: errRun, wantRan: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c exclusiveCase) check(t *testing.T) {
	ran := false
	exclusive := migration.Pool{Instances: pool.New(nil, nil, nil)}

	err := exclusive.Exclusive(t.Context(), "demo", func(_ context.Context) error {
		ran = true
		return c.runErr
	})

	require.ErrorIs(t, err, c.runErr)
	require.Equal(t, c.wantRan, ran)
}
