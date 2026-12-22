package convert_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestCodeActionParamsCarryTheRangeAndDiagnostics(t *testing.T) {
	rng := span.Range{
		Start: span.Position{Line: 1, Character: 0},
		End:   span.Position{Line: 2, Character: 5},
	}
	p := convert.CodeActionParams("/p/main.go", rng, nil)

	r := objectAt(t, p, "range")
	assert.Equal(t, 1, objectAt(t, r, "start")["line"])
	assert.Equal(t, 5, objectAt(t, r, "end")["character"])
	assert.Contains(t, objectAt(t, p, "context"), "diagnostics")
}

func TestExecuteCommandParamsOmitNullArguments(t *testing.T) {
	cases := []struct {
		name      string
		arguments json.RawMessage
		wantArgs  bool
	}{
		{name: "no arguments", arguments: nil, wantArgs: false},
		{name: "null arguments", arguments: json.RawMessage(`null`), wantArgs: false},
		{name: "arguments", arguments: json.RawMessage(`[1]`), wantArgs: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := convert.ExecuteCommandParams("gopls.tidy", tc.arguments)
			assert.Equal(t, "gopls.tidy", params["command"])
			_, hasArgs := params["arguments"]
			assert.Equal(t, tc.wantArgs, hasArgs)
		})
	}
}

func TestFormattingParamsCarryTheOptions(t *testing.T) {
	p := convert.FormattingParams("/p/main.go", lsp.FormattingOptions{TabSize: 4, InsertSpaces: true})

	options := objectAt(t, p, "options")
	assert.Equal(t, 4, options["tabSize"])
	assert.Equal(t, true, options["insertSpaces"])
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}
