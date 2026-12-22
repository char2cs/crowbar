package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecodeTable_NamesTheKeyOfAFailingEntry(t *testing.T) {
	testCases := []struct {
		name     string
		decode   func(string) error
		document string
	}{
		{
			"field map",
			func(document string) error {
				_, err := decodeFieldMap(document)
				return err
			},
			"ok: a\ntool_name: { first_present: [] }",
		},
		{
			"when map",
			func(document string) error {
				_, err := decodeWhenMap(document)
				return err
			},
			"ok: a\ntool_name: { any_of: [] }",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.ErrorContains(t, testCase.decode(testCase.document), `"tool_name"`)
		})
	}
}

func TestDecodeTable_RejectsANonMapping(t *testing.T) {
	_, err := decodeFieldMap("plain")

	assert.ErrorContains(t, err, "want a mapping")
}
