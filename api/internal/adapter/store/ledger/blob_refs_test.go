package ledger_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestRead_ABlobRefIsInUseWhileAToolCallCarriesIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	call := func(
		chatID,
		input,
		result string,
	) {
		r, err := ledgerrow.NewRow(ledgerrow.KindToolCall, "T1", "", ledgertool.Call{
			ToolID: "tool-1", Phase: ledgertool.Post, InputRef: input, ResultRef: result,
		})
		require.NoError(t, err)
		_, _, err = s.Append(ctx, chatID, r)
		require.NoError(t, err)
	}
	call("c1", "sha256:in", "sha256:out")
	call("c2", "sha256:in", "")

	refs, err := s.BlobRefs(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, []string{"sha256:in", "sha256:out"}, refs)

	require.NoError(t, s.Forget(ctx, "c1"))
	inUse, err := s.RefsInUse(ctx, refs)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"sha256:in": true}, inUse, "another chat still carries only the input")
}

func TestRead_RefsInUseChecksABatchInOnePass(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	call := func(
		chatID,
		input,
		result string,
	) {
		r, err := ledgerrow.NewRow(ledgerrow.KindToolCall, "T1", "", ledgertool.Call{
			ToolID: "tool-1", Phase: ledgertool.Post, InputRef: input, ResultRef: result,
		})
		require.NoError(t, err)
		_, _, err = s.Append(ctx, chatID, r)
		require.NoError(t, err)
	}
	call("c1", "sha256:in", "sha256:out")
	call("c2", "sha256:in", "")

	require.NoError(t, s.Forget(ctx, "c1"))
	inUse, err := s.RefsInUse(ctx, []string{"sha256:in", "sha256:out", "sha256:missing"})
	require.NoError(t, err)
	assert.True(t, inUse["sha256:in"], "another chat still carries it")
	assert.False(t, inUse["sha256:out"])
	assert.False(t, inUse["sha256:missing"])

	empty, err := s.RefsInUse(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestRead_ARowThatCannotBeReadStillHoldsTheFileItNames(
	t *testing.T,
) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	row := mustRow(t, ledgerrow.KindToolCall, "T1", ledgertool.Call{ToolID: "tool-1", Phase: ledgertool.Post, ResultRef: "sha256:torn"})
	_, _, err = s.Append(t.Context(), "c1", row)
	require.NoError(t, err)
	require.NoError(t, db.Exec("UPDATE chat_ledger SET body = ?", `{"resultRef":"sha256:torn"`).Error)

	inUse, err := s.RefsInUse(t.Context(), []string{"sha256:torn", "sha256:other"})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"sha256:torn": true}, inUse)
}

func TestRead_RefsInUseNeverReadsTheWholeHistory(t *testing.T) {
	db := openDB(t, ":memory:")
	_, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)

	for _, statement := range ledgerstore.RefStatements() {
		var plan []struct{ Detail string }
		require.NoError(t, db.Raw("EXPLAIN QUERY PLAN "+statement, sql.Named("refs", `["sha256:in"]`)).Scan(&plan).Error)

		require.NotEmpty(t, plan)
		assert.NotContains(t, fmt.Sprint(plan), "SCAN chat_ledger}", statement)
		assert.Contains(t, fmt.Sprint(plan), "USING INDEX chat_ledger_", statement)
	}
}
