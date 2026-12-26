package wire_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func decodeFieldMap(document string) (
	fields wire.FieldMap,
	err error,
) {
	err = yaml.Unmarshal([]byte(document), &fields)
	return fields, err
}

func TestFieldMap_DecodesPathsAndFirstPresent(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		want     expr.Expr
	}{
		{"plain path", "session_id: thread.id", expr.Paths("thread.id")},
		{"first present", "session_id: { first_present: [item.tool, item.type] }", expr.Paths("item.tool", "item.type")},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fields, err := decodeFieldMap(testCase.document)

			require.NoError(t, err)
			assert.Equal(t, testCase.want, fields["session_id"])
		})
	}
}

func TestFieldMap_RejectsANonMapping(t *testing.T) {
	_, err := decodeFieldMap("[a, b]")

	assert.ErrorContains(t, err, "spec: map")
}
