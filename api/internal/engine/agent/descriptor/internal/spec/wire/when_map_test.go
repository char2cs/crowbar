package wire_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func decodeWhenMap(document string) (
	when wire.WhenMap,
	err error,
) {
	err = yaml.Unmarshal([]byte(document), &when)
	return when, err
}

func TestWhenMap_Decodes(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		want     []string
	}{
		{"plain value", "item.type: commandExecution", []string{"commandExecution"}},
		{"any_of", "item.type: { any_of: [commandExecution, fileChange] }", []string{"commandExecution", "fileChange"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			when, err := decodeWhenMap(testCase.document)

			require.NoError(t, err)
			assert.Equal(t, testCase.want, when["item.type"])
		})
	}
}

func TestWhenMap_RejectsANonMapping(t *testing.T) {
	_, err := decodeWhenMap("[a, b]")

	assert.ErrorContains(t, err, "spec: when")
}
