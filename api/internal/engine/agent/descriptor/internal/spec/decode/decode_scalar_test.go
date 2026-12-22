package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestDecodeScalar_ADeclaredPathDecodesAsIs(t *testing.T) {
	fields, err := decodeFieldMap("session_id: item.id")

	require.NoError(t, err)
	assert.Equal(t, "item.id", fields["session_id"].Literal())
}

func TestDecodeScalar_RejectsAScalarThatIsNotAString(t *testing.T) {
	_, err := decodeWhenMap("item.type: [a]")

	assert.Error(t, err)
}

func TestOperatorList_RejectsAnOperatorMappingThatIsNotExactlyOneKnownKey(t *testing.T) {
	testCases := []struct {
		name          string
		document      string
		wantContained string
	}{
		{"two keys", "x: { first_present: [a], extra: b }", "exactly one key"},
		{"unknown operator", "x: { any_of: [a] }", `unknown operator "any_of"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeFieldMap(testCase.document)

			assert.ErrorContains(t, err, testCase.wantContained)
		})
	}
}

func decodeWhenMap(document string) (
	when wire.WhenMap,
	err error,
) {
	err = yaml.Unmarshal([]byte(document), &when)
	return when, err
}
