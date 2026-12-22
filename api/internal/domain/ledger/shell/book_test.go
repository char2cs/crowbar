package shell_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
)

func shellRow(
	t *testing.T,
	turnID,
	scope string,
	body ledgershell.Body,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindShell, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func fold(
	t *testing.T,
	rows ...ledgerrow.Row,
) (b ledgershell.Book) {
	t.Helper()
	for _, r := range rows {
		b.Apply(r)
	}
	return b
}

func TestShellBook_AStoppingShellStaysLiveUntilItEnds(t *testing.T) {
	start := shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.Start, ShellID: "s"})
	stopping := shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.Stopping, ShellID: "s"})
	end := shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.End, ShellID: "s", Status: ledgershell.Stopped})

	b := fold(t, start, stopping)
	sh, _ := b.Of("s")
	assert.True(t, sh.Live())
	assert.True(t, sh.Stopping)

	b = fold(t, start, stopping, end)
	sh, _ = b.Of("s")
	assert.False(t, sh.Live())
}

func TestShellBook_AShellRunsUntilItsFirstEnd(t *testing.T) {
	start := shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.Start, ShellID: "s", Command: "make dev", Label: "dev"})
	b := fold(t, start)

	sh, ok := b.Of("s")
	require.True(t, ok)
	assert.True(t, sh.Live())

	b = fold(t, start,
		shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.End, ShellID: "s", Status: ledgershell.Failed}),
		shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.End, ShellID: "s", Status: ledgershell.Stopped}))
	sh, _ = b.Of("s")
	assert.False(t, sh.Live())
	assert.Equal(t, ledgershell.Failed, sh.Status, "its first end is its end")
}

func TestShellBook_StopEndsTheLiveShellsItSelectsAndNoOthers(t *testing.T) {
	start := func(
		turnID,
		id string,
	) ledgerrow.Row {
		return shellRow(t, turnID, "", ledgershell.Body{Phase: ledgershell.Start, ShellID: id})
	}
	b := fold(t, start("T1", "a"), start("T2", "kept"))

	b.Stop(func(sh ledgershell.Shell) bool { return sh.TurnID == "T1" })

	a, _ := b.Of("a")
	assert.Equal(t, ledgershell.Stopped, a.Status, "its process died with the runner")
	kept, _ := b.Of("kept")
	assert.True(t, kept.Live(), "another runner's shell stays")
}

func TestShellBook_ListsTheLiveShellsWithTheirScopes(t *testing.T) {
	start := func(
		id,
		scope string,
	) ledgerrow.Row {
		return shellRow(t, "T1", scope, ledgershell.Body{Phase: ledgershell.Start, ShellID: id})
	}
	b := fold(t, start("b", "agent-1"), start("a", ""), start("done", ""),
		shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.End, ShellID: "done", Status: ledgershell.Finished}))

	assert.Equal(t, []string{"a", "b"}, b.Live())
	main, _ := b.Of("a")
	delegated, _ := b.Of("b")
	assert.Empty(t, main.Scope)
	assert.Equal(t, "agent-1", delegated.Scope)
}

func TestShellBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	b := fold(t, shellRow(t, "T1", "", ledgershell.Body{Phase: ledgershell.Start, ShellID: "a"}))
	clone := b.Clone()

	b.Stop(func(ledgershell.Shell) bool { return true })

	sh, _ := clone.Of("a")
	assert.True(t, sh.Live())
}
