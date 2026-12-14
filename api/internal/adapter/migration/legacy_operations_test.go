package migration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func TestReadLegacyOperations(t *testing.T) {
	tests := []struct {
		name       string
		statements []string
		want       []legacyOperation
	}{
		{
			name: "rows come back ordered by id with their subject and state",
			statements: []string{
				"CREATE TABLE operations (id TEXT PRIMARY KEY, kind TEXT, subject_kind TEXT, subject_id TEXT, project_id TEXT, label TEXT, state TEXT, items TEXT, error TEXT, dismissed NUMERIC, version INTEGER, created_at DATETIME, updated_at DATETIME)",
				"INSERT INTO operations (id, kind, subject_kind, subject_id, state, dismissed) VALUES ('o2', 'git.push', 'chat', 'c1', 'failed', 1), ('o1', 'git.pull', 'workspace', 'w1', 'running', 0)",
			},
			want: []legacyOperation{
				{ID: "o1", Kind: "git.pull", Subject: legacyEntityRef{Kind: "workspace", ID: "w1"}, State: "running"},
				{ID: "o2", Kind: "git.push", Subject: legacyEntityRef{Kind: legacyEntityChat, ID: "c1"}, State: legacyOpFailed, Dismissed: true},
			},
		},
		{name: "a fresh home holds no operations"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, readOperationRecords(t, tt.statements))
		})
	}
}

func readOperationRecords(
	t *testing.T,
	statements []string,
) (
	records []legacyOperation,
) {
	t.Helper()
	view := openView(t)
	for _, statement := range statements {
		require.NoError(t, view.Exec(statement).Error)
	}
	operations, err := ReadLegacyOperations(context.Background(), view)
	require.NoError(t, err)
	records, err = operations.Operations(context.Background(), home.Home{})
	require.NoError(t, err)
	return records
}
