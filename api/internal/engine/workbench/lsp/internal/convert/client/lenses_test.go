package client_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
)

func TestClientLensesPassesThroughWhatDoesNotDecode(t *testing.T) {
	for _, raw := range []string{`null`, `"x"`, `42`} {
		assert.Equal(t, raw, string(client.ClientLenses(json.RawMessage(raw), runsOnly())))
	}
}

func TestClientLensesReplacesAnUnrunnableCommandWithItsTitle(t *testing.T) {
	raw := json.RawMessage(`{"range":{},"command":{"title":"Run","command":"editor.run"}}`)
	got := client.ClientLenses(raw, runsOnly())
	assert.JSONEq(t, `{"range":{},"command":{"title":"Run","command":""}}`, string(got))
}
