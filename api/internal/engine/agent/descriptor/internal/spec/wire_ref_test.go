package spec_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestWireRef_Accessors(t *testing.T) {
	testCases := []struct {
		name      string
		ref       spec.WireRef
		wantNames []string
		wantName  string
		wantEmpty bool
	}{
		{"single name", spec.WireRef{"turn/completed"}, []string{"turn/completed"}, "turn/completed", false},
		{"first alternative names it", spec.WireRef{"first/call", "second/call"}, []string{"first/call", "second/call"}, "first/call", false},
		{"nil", nil, nil, "", true},
		{"empty list", spec.WireRef{}, nil, "", true},
		{"blank names", spec.WireRef{"", "  "}, nil, "", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.wantNames, testCase.ref.Names())
			assert.Equal(t, testCase.wantName, testCase.ref.Name())
			assert.Equal(t, testCase.wantEmpty, testCase.ref.Empty())
		})
	}
}

func TestWireRef_HasAnswersToEveryName(t *testing.T) {
	ref := spec.WireRef{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}

	assert.True(t, ref.Has("item/commandExecution/requestApproval"))
	assert.True(t, ref.Has("item/fileChange/requestApproval"))
	assert.False(t, ref.Has("item/permissions/requestApproval"))
	assert.False(t, spec.WireRef(nil).Has(""))
}

func TestWireRef_Decodes(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		want     spec.WireRef
	}{
		{"plain scalar", `turn/completed`, spec.WireRef{"turn/completed"}},
		{"list", "- item/a\n- item/b\n", spec.WireRef{"item/a", "item/b"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var ref spec.WireRef

			require.NoError(t, yaml.Unmarshal([]byte(testCase.document), &ref))
			assert.Equal(t, testCase.want, ref)
		})
	}
}

func TestWireRef_DecodeRejects(t *testing.T) {
	testCases := []struct {
		name      string
		document  string
		wantGlyph bool
	}{
		{"empty list", `[]`, false},
		{"mapping", `{a: b}`, false},
		{"list of mappings", `[{a: b}]`, false},
		{"scalar with the glyph", `item/a || item/b`, true},
		{"list element with the glyph", "- item/a || item/b\n- item/other\n", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var ref spec.WireRef
			err := yaml.Unmarshal([]byte(testCase.document), &ref)

			require.Error(t, err)
			var glyph *spec.AlternationGlyphError
			assert.Equal(t, testCase.wantGlyph, errors.As(err, &glyph))
		})
	}
}
