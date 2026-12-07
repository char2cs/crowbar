package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func scoped[B any](
	t *testing.T,
	kind transcript.Kind,
	turnID,
	scope string,
	body B,
) transcript.Row {
	t.Helper()
	r, err := transcript.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func toolCall(
	t *testing.T,
	scope,
	toolID,
	phase,
	name string,
) transcript.Row {
	t.Helper()
	return scoped(t, transcript.KindToolCall, "T1", scope, transcript.ToolCall{ToolID: toolID, Phase: phase, Name: name})
}

func TestState_KeepsWhatARetriedToolPhaseIsRecognisedBy(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		toolCall(t, "", "tool-1", transcript.ToolPre, "Bash"),
		toolCall(t, "A", "tool-1", transcript.ToolPre, "Bash"),
		toolCall(t, "", "tool-1", transcript.ToolPost, ""),
	))

	assert.True(t, st.HasToolPhase("", "tool-1", transcript.ToolPre))
	assert.True(t, st.HasToolPhase("", "tool-1", transcript.ToolPost))
	assert.False(t, st.HasToolPhase("A", "tool-1", transcript.ToolPost), "a scope's call is its own")
	turn, ok := st.ToolTurn("A", "tool-1")
	require.True(t, ok)
	assert.Equal(t, "T1", turn)
}

func TestState_ToolAimIsWhatItsFirstPhaseSaid(t *testing.T) {
	pre := scoped(t, transcript.KindToolCall, "T1", "", transcript.ToolCall{
		ToolID: "c1", Phase: transcript.ToolPre, Name: "fileChange", Kind: transcript.ToolKindEdit, Target: "/old/a.txt",
	})
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), pre, toolCall(t, "", "c1", transcript.ToolPost, "")))

	kind, target := st.ToolAim("", "c1")
	assert.Equal(t, transcript.ToolKindEdit, kind)
	assert.Equal(t, "/old/a.txt", target)
}

func TestState_OpenToolIsTheNewestUnfinishedCallOfItsName(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		toolCall(t, "", "old", transcript.ToolPre, "Bash"),
		toolCall(t, "", "new", transcript.ToolPre, "Bash"),
		toolCall(t, "", "other", transcript.ToolPre, "Edit"),
		toolCall(t, "", "new", transcript.ToolFail, "Bash"),
	))

	id, ok, _ := st.OpenTool("", "Bash", "")
	require.True(t, ok)
	assert.Equal(t, "old", id, "a failed call is closed")
	_, ok, open := st.OpenTool("A", "Bash", "")
	assert.False(t, ok)
	assert.False(t, open)
}

func TestState_OpenToolOfAnInputIsTheCallGivenThatInput(t *testing.T) {
	keyed := func(
		id,
		input string,
	) transcript.Row {
		return scoped(t, transcript.KindToolCall, "T1", "", transcript.ToolCall{
			ToolID: id, Phase: transcript.ToolPre, Name: "Bash", InputKey: transcript.InputKey([]byte(input)),
		})
	}
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), keyed("ls", `{"command":"ls","timeout":5}`), keyed("pwd", `{"command":"pwd"}`),
		toolCall(t, "", "unkeyed", transcript.ToolPre, "Read"),
	))

	for name, tc := range map[string]struct{ name, input, want string }{
		"the older call's input, reordered": {"Bash", `{ "timeout": 5, "command": "ls" }`, "ls"},
		"the newer call's input":            {"Bash", `{"command":"pwd"}`, "pwd"},
		"no input":                          {"Bash", "", "pwd"},
		"a call of no recorded input":       {"Read", `{"file_path":"a.go"}`, "unkeyed"},
	} {
		t.Run(name, func(t *testing.T) {
			id, ok, _ := st.OpenTool("", tc.name, transcript.InputKey([]byte(tc.input)))
			require.True(t, ok)
			assert.Equal(t, tc.want, id)
		})
	}
	_, ok, open := st.OpenTool("", "Bash", transcript.InputKey([]byte(`{"command":"rm"}`)))
	assert.False(t, ok, "an input no open call of its name was given binds to none")
	assert.True(t, open, "while calls of its name are open")

	raw := toolCall(t, "", "raw", transcript.ToolPre, "Bash")
	raw.Seq = st.Head() + 1
	st.Apply(raw)
	id, _, _ := st.OpenTool("", "Bash", transcript.InputKey([]byte(`{"command":"pwd"}`)))
	assert.Equal(t, "pwd", id, "the call given the input wins over a newer one of no recorded input")
	id, _, _ = st.OpenTool("", "Bash", transcript.InputKey([]byte(`{"command":"rm"}`)))
	assert.Equal(t, "raw", id)
}

func TestInputKey_IsTheSameForEqualJSONAndNoneWithoutIt(t *testing.T) {
	assert.Equal(t, transcript.InputKey([]byte(`{"a":1,"b":[true,null]}`)), transcript.InputKey([]byte("{\"b\": [true, null],\n \"a\": 1}")))
	assert.NotEqual(t, transcript.InputKey([]byte(`{"a":1}`)), transcript.InputKey([]byte(`{"a":"1"}`)))
	assert.NotEqual(t, transcript.InputKey([]byte(`{"n":9007199254740993}`)), transcript.InputKey([]byte(`{"n":9007199254740992}`)),
		"two numbers a float cannot tell apart are still two inputs")
	assert.Empty(t, transcript.InputKey(nil))
	assert.Empty(t, transcript.InputKey([]byte(`{"a":`)), "a truncated input names no call")
}

func TestCheck_AToolCallNeedsAnIDAndAPhase(t *testing.T) {
	require.NoError(t, transcript.Check(transcript.State{}, toolCall(t, "", "t", transcript.ToolPre, "Bash")))
	require.ErrorIs(t, transcript.Check(transcript.State{}, toolCall(t, "", "", transcript.ToolPre, "Bash")), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, toolCall(t, "", "t", "later", "Bash")), transcript.ErrMalformedRow)
}

func TestState_AnOpenCallIsFoundByItsProcessHandle(t *testing.T) {
	pre := scoped(t, transcript.KindToolCall, "T1", "", transcript.ToolCall{
		ToolID: "c1", Phase: transcript.ToolPre, Name: "run", Kind: transcript.ToolKindExecute, Cwd: "/work", Ref: "77",
	})
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), pre))

	cwd, handle := st.ToolRun("", "c1")
	assert.Equal(t, "/work", cwd)
	assert.Equal(t, "77", handle)
	id, ok := st.OpenToolOfRef("", "77")
	assert.True(t, ok)
	assert.Equal(t, "c1", id)
	assert.True(t, st.ToolOpen("", "c1"))

	closed := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), pre, toolCall(t, "", "c1", transcript.ToolPost, "run")))
	_, ok = closed.OpenToolOfRef("", "77")
	assert.False(t, ok, "a completed call holds no process")
	assert.False(t, closed.ToolOpen("", "c1"))
	_, ok = st.OpenToolOfRef("", "")
	assert.False(t, ok)
}
