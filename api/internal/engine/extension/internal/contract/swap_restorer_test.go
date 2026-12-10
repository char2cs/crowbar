package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

var _ contract.ExportMigrateSwap = (*contract.SwapRestorer)(nil)

type rollbackFake struct {
	err   error
	calls []domain.ExtensionID
}

func (r *rollbackFake) Rollback(
	extension domain.ExtensionID,
) error {
	r.calls = append(r.calls, extension)
	return r.err
}

type recordRollbackFake struct {
	rollbackFake
}

func (r *recordRollbackFake) Rollback(
	_ context.Context,
	extension domain.ExtensionID,
) error {
	return r.rollbackFake.Rollback(extension)
}

func TestSwapRestorerRestore(t *testing.T) {
	boom := errors.New("disk full")
	tests := []struct {
		name         string
		versionsErr  error
		recordsErr   error
		wantRestored bool
		wantErr      error
		wantRecords  int
	}{
		{name: "both roll back", wantRestored: true, wantRecords: 1},
		{name: "no previous version is not an error", versionsErr: model.NotFound{What: "previous version"}},
		{name: "a version failure is reported", versionsErr: boom, wantErr: boom},
		{name: "a record failure is reported", recordsErr: boom, wantErr: boom, wantRecords: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			versions := &rollbackFake{err: tt.versionsErr}
			records := &recordRollbackFake{rollbackFake{err: tt.recordsErr}}

			restored, err := contract.NewSwapRestorer(versions, records).Restore(context.Background(), "git")

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantRestored, restored)
			require.Equal(t, []domain.ExtensionID{"git"}, versions.calls)
			require.Len(t, records.calls, tt.wantRecords)
		})
	}
}
