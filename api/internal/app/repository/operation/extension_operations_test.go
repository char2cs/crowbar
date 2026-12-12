package operation_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	extensionport "github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var (
	_ extensionport.OperationStarter  = (*operation.ExtensionOperations)(nil)
	_ extensionport.OperationLease    = (*operation.ExtensionOperations)(nil)
	_ extensionport.OperationCancel   = (*operation.ExtensionOperations)(nil)
	_ extensionport.OperationFinisher = (*operation.ExtensionOperations)(nil)
)

const gitExtension = domain.ExtensionID("git")

func startedExtension(
	t *testing.T,
) (
	repo *repository,
	extension *operation.ExtensionOperations,
	id string,
) {
	t.Helper()
	ctx := context.Background()
	repo, db := newRepo(t)
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	extension, err := operation.NewExtensionOperations(ctx, db, stepClock{at: &at})
	require.NoError(t, err)
	id, err = extension.Start(ctx, gitExtension, kind, "Adding worktree", "wt-key", threadID, domain.UserOrigin())
	require.NoError(t, err)
	return repo, extension, id
}

func TestExtensionOperationsStart(t *testing.T) {
	t.Parallel()

	repo, _, id := startedExtension(t)

	held, err := repo.Get(context.Background(), id)

	require.NoError(t, err)
	require.NotNil(t, held)
	assert.Equal(t, domainoperation.Running, held.State)
	assert.Equal(t, kind, held.Kind)
	assert.Equal(t, "wt-key", held.Folder)
	assert.Equal(t, threadID, held.Thread)
}

func TestExtensionOperationsStartRefusesTheSameWorkTwice(t *testing.T) {
	t.Parallel()

	_, extension, _ := startedExtension(t)

	_, err := extension.Start(context.Background(), gitExtension, kind, "again", "wt-key", threadID, domain.UserOrigin())

	require.Error(t, err)
}

func TestExtensionOperationsLease(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		act  func(ctx context.Context, extension *operation.ExtensionOperations, id string) error
		want string
	}{
		{
			name: "renew pushes the lease out",
			act: func(ctx context.Context, extension *operation.ExtensionOperations, id string) error {
				return extension.Renew(ctx, id)
			},
			want: "",
		},
		{
			name: "save-state keeps what a retry needs",
			act: func(ctx context.Context, extension *operation.ExtensionOperations, id string) error {
				return extension.SaveState(ctx, id, json.RawMessage(`{"branch":"feat-x"}`))
			},
			want: `{"branch":"feat-x"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			repo, extension, id := startedExtension(t)

			require.NoError(t, tc.act(ctx, extension, id))

			held, err := repo.Get(ctx, id)
			require.NoError(t, err)
			assert.Equal(t, domainoperation.Running, held.State)
			assert.Equal(t, tc.want, string(held.RetryState))
		})
	}
}

func TestExtensionOperationsCancelled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		cancel bool
		want   bool
	}{
		{name: "a running operation is not cancelled"},
		{name: "a cancelled operation is", cancel: true, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			repo, extension, id := startedExtension(t)
			if tc.cancel {
				_, err := repo.Cancel(ctx, id)
				require.NoError(t, err)
			}

			got, err := extension.Cancelled(ctx, id)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestExtensionOperationsFinish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		finish    func(ctx context.Context, extension *operation.ExtensionOperations, id string) error
		wantState domainoperation.State
		wantError string
	}{
		{
			name: "succeed settles it",
			finish: func(ctx context.Context, extension *operation.ExtensionOperations, id string) error {
				return extension.Succeed(ctx, id, "Worktree ready")
			},
			wantState: domainoperation.Succeeded,
		},
		{
			name: "fail records the reason",
			finish: func(ctx context.Context, extension *operation.ExtensionOperations, id string) error {
				return extension.Fail(ctx, id, "git is off")
			},
			wantState: domainoperation.Failed,
			wantError: "git is off",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			repo, extension, id := startedExtension(t)

			require.NoError(t, tc.finish(ctx, extension, id))

			held, err := repo.Get(ctx, id)
			require.NoError(t, err)
			assert.Equal(t, tc.wantState, held.State)
			if tc.wantError != "" {
				require.NotNil(t, held.Error)
				assert.Equal(t, tc.wantError, held.Error.Message)
			}
		})
	}
}

func TestNewExtensionOperationsRefusesClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sql, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sql.Close())

	_, err = operation.NewExtensionOperations(context.Background(), db, tickClock{})

	require.Error(t, err)
}
