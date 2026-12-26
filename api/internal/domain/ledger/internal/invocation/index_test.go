package invocation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/internal/invocation"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func call(
	t *testing.T,
	turnID,
	scope string,
	c ledgertool.Call,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindToolCall, turnID, scope, c)
	require.NoError(t, err)
	return r
}

func phased(
	t *testing.T,
	scope,
	toolID,
	phase,
	name string,
) ledgerrow.Row {
	t.Helper()
	return call(t, "T1", scope, ledgertool.Call{ToolID: toolID, Phase: phase, Name: name})
}

func fold(rows ...ledgerrow.Row) (i invocation.Index) {
	for n, r := range rows {
		r.Seq = int64(n + 1)
		i.Apply(r)
	}
	return i
}

func TestIndex_KeepsWhatARetriedToolPhaseIsRecognisedBy(t *testing.T) {
	i := fold(
		phased(t, "", "tool-1", ledgertool.Pre, "Bash"),
		phased(t, "A", "tool-1", ledgertool.Pre, "Bash"),
		phased(t, "", "tool-1", ledgertool.Post, ""),
	)

	assert.True(t, i.HasPhase("", "tool-1", ledgertool.Pre))
	assert.True(t, i.HasPhase("", "tool-1", ledgertool.Post))
	assert.False(t, i.HasPhase("A", "tool-1", ledgertool.Post), "a scope's call is its own")
	turn, ok := i.Turn("A", "tool-1")
	require.True(t, ok)
	assert.Equal(t, "T1", turn)
}

func TestIndex_AimIsWhatItsFirstPhaseSaid(t *testing.T) {
	pre := call(t, "T1", "", ledgertool.Call{
		ToolID: "c1", Phase: ledgertool.Pre, Name: "fileChange", Kind: ledgertool.KindEdit, Target: "/old/a.txt",
	})
	i := fold(pre, phased(t, "", "c1", ledgertool.Post, ""))

	kind, target := i.Aim("", "c1")

	assert.Equal(t, ledgertool.KindEdit, kind)
	assert.Equal(t, "/old/a.txt", target)
}

func TestIndex_OpenIsTheNewestUnfinishedCallOfItsName(t *testing.T) {
	i := fold(
		phased(t, "", "old", ledgertool.Pre, "Bash"),
		phased(t, "", "new", ledgertool.Pre, "Bash"),
		phased(t, "", "other", ledgertool.Pre, "Edit"),
		phased(t, "", "new", ledgertool.Fail, "Bash"),
	)

	id, ok, _ := i.Open("", "Bash", "")
	require.True(t, ok)
	assert.Equal(t, "old", id, "a failed call is closed")
	_, ok, open := i.Open("A", "Bash", "")
	assert.False(t, ok)
	assert.False(t, open)
}

func TestIndex_OpenOfAnInputIsTheCallGivenThatInput(t *testing.T) {
	keyed := func(
		id,
		input string,
	) ledgerrow.Row {
		return call(t, "T1", "", ledgertool.Call{
			ToolID: id, Phase: ledgertool.Pre, Name: "Bash", InputKey: ledgertool.InputKey([]byte(input)),
		})
	}
	i := fold(keyed("ls", `{"command":"ls","timeout":5}`), keyed("pwd", `{"command":"pwd"}`),
		phased(t, "", "unkeyed", ledgertool.Pre, "Read"))

	for name, tc := range map[string]struct{ name, input, want string }{
		"the older call's input, reordered": {"Bash", `{ "timeout": 5, "command": "ls" }`, "ls"},
		"the newer call's input":            {"Bash", `{"command":"pwd"}`, "pwd"},
		"no input":                          {"Bash", "", "pwd"},
		"a call of no recorded input":       {"Read", `{"file_path":"a.go"}`, "unkeyed"},
	} {
		t.Run(name, func(t *testing.T) {
			id, ok, _ := i.Open("", tc.name, ledgertool.InputKey([]byte(tc.input)))
			require.True(t, ok)
			assert.Equal(t, tc.want, id)
		})
	}
	_, ok, open := i.Open("", "Bash", ledgertool.InputKey([]byte(`{"command":"rm"}`)))
	assert.False(t, ok, "an input no open call of its name was given binds to none")
	assert.True(t, open, "while calls of its name are open")
	assert.True(t, i.HasInput("", "pwd"))
	assert.False(t, i.HasInput("", "unkeyed"))

	i.Apply(phased(t, "", "raw", ledgertool.Pre, "Bash"))
	id, _, _ := i.Open("", "Bash", ledgertool.InputKey([]byte(`{"command":"pwd"}`)))
	assert.Equal(t, "pwd", id, "the call given the input wins over a newer one of no recorded input")
	id, _, _ = i.Open("", "Bash", ledgertool.InputKey([]byte(`{"command":"rm"}`)))
	assert.Equal(t, "raw", id)
}

func TestIndex_AnOpenCallIsFoundByItsProcessHandle(t *testing.T) {
	pre := call(t, "T1", "", ledgertool.Call{
		ToolID: "c1", Phase: ledgertool.Pre, Name: "run", Kind: ledgertool.KindExecute, Cwd: "/work", Ref: "77",
	})
	i := fold(pre)

	cwd, handle := i.Run("", "c1")
	assert.Equal(t, "/work", cwd)
	assert.Equal(t, "77", handle)
	id, ok := i.OpenOfRef("", "77")
	assert.True(t, ok)
	assert.Equal(t, "c1", id)
	assert.True(t, i.IsOpen("", "c1"))

	closed := fold(pre, phased(t, "", "c1", ledgertool.Post, "run"))
	_, ok = closed.OpenOfRef("", "77")
	assert.False(t, ok, "a completed call holds no process")
	assert.False(t, closed.IsOpen("", "c1"))
	_, ok = i.OpenOfRef("", "")
	assert.False(t, ok)
}

func TestIndex_ForgetDropsATurnsCallsOnly(t *testing.T) {
	i := fold(
		call(t, "T1", "", ledgertool.Call{ToolID: "old", Phase: ledgertool.Pre, Name: "Bash"}),
		call(t, "T2", "", ledgertool.Call{ToolID: "new", Phase: ledgertool.Pre, Name: "Bash"}),
	)
	clone := i.Clone()

	i.Forget("T1")

	assert.False(t, i.HasPhase("", "old", ledgertool.Pre))
	assert.True(t, i.HasPhase("", "new", ledgertool.Pre))
	assert.True(t, clone.HasPhase("", "old", ledgertool.Pre), "a clone must not see a forget of its original")
}
