package output

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

func TestEmitters(t *testing.T) {
	var asText, asJSON bytes.Buffer

	require.NoError(t, Text(local.Local{}).Record(&asText, Summary("quill", "1.0.0", "off")))
	require.NoError(t, JSON().Record(&asJSON, Summary("quill", "1.0.0", "off")))

	assert.Equal(t, "quill 1.0.0 off\n", asText.String())
	assert.JSONEq(t, `{"id":"quill","version":"1.0.0","state":"off"}`, asJSON.String())
}
