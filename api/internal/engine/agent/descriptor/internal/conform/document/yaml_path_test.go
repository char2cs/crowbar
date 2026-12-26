package document

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorLine_ReadsTheDecoderLine(t *testing.T) {
	assert.Equal(t, 12, ErrorLine("yaml: line 12: field x not found"))
	assert.Zero(t, ErrorLine("no line here"))
}

func TestParent_DropsTheLastSegmentOrIndex(t *testing.T) {
	cases := map[string]string{
		"a.b.c":     "a.b",
		"a.b[2]":    "a.b",
		"a[1].b":    "a[1]",
		"a":         "",
		"":          "",
		"a.b[1][2]": "a.b[1]",
	}
	for path, want := range cases {
		assert.Equal(t, want, parent(path), path)
	}
}

func TestJoin_PrefixesOnlyWhenThereIsOne(t *testing.T) {
	assert.Equal(t, "key", join("", "key"))
	assert.Equal(t, "a.key", join("a", "key"))
}
