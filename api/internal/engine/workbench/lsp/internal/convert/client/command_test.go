package client_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
)

func runsOnly(
	names ...string,
) func(string) bool {
	return func(candidate string) bool {
		return slices.Contains(names, candidate)
	}
}

func TestMalformedCommandsAreDroppedAndTheRestKept(t *testing.T) {
	actions := client.ClientCodeActions("/w", json.RawMessage(`[
		{"title":"Bad","command":{"title":"t","command":7}},
		{"title":"Bare","command":7},
		{"title":"Tidy","command":{"title":"t","command":"gopls.tidy"}}
	]`), runsOnly("gopls.tidy"))
	assert.JSONEq(t, `[{"title":"Tidy","command":{"title":"t","command":"gopls.tidy"}}]`, string(actions))

	lenses := client.ClientLenses(json.RawMessage(`[
		{"range":{"a":1},"command":{"title":"t","command":7}},
		{"range":{"a":2},"command":{"title":5,"command":"x"}},
		{"range":{"a":3},"command":{"title":"run","command":"gopls.test"}}
	]`), runsOnly("gopls.test"))
	assert.JSONEq(t, `[{"range":{"a":3},"command":{"title":"run","command":"gopls.test"}}]`, string(lenses))

	resolved := client.ClientLenses(json.RawMessage(`{"range":{},"command":{"title":"t","command":7}}`), runsOnly())
	assert.JSONEq(t, `null`, string(resolved))
}
