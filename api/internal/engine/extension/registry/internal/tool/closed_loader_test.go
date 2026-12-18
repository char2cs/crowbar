package tool_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestClosedLoaderRefusesRemoteReferences(t *testing.T) {
	tests := []struct {
		name   string
		schema string
	}{
		{name: "https", schema: `{"$ref":"https://example.com/s.json"}`},
		{name: "file", schema: `{"properties":{"a":{"$ref":"file:///etc/s.json"}}}`},
		{name: "relative", schema: `{"$ref":"other.json"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := buildWithSchema(tt.schema)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.ErrorContains(t, err, "remote reference")
		})
	}
}
