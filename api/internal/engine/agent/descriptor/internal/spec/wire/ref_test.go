package wire_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestWireRef_Accessors(t *testing.T) {
	testCases := []struct {
		name      string
		ref       wire.Ref
		wantNames []string
		wantName  string
		wantEmpty bool
	}{
		{"single name", wire.Ref{"turn/completed"}, []string{"turn/completed"}, "turn/completed", false},
		{"first alternative names it", wire.Ref{"first/call", "second/call"}, []string{"first/call", "second/call"}, "first/call", false},
		{"nil", nil, nil, "", true},
		{"empty list", wire.Ref{}, nil, "", true},
		{"blank names", wire.Ref{"", "  "}, nil, "", true},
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
	ref := wire.Ref{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}

	assert.True(t, ref.Has("item/commandExecution/requestApproval"))
	assert.True(t, ref.Has("item/fileChange/requestApproval"))
	assert.False(t, ref.Has("item/permissions/requestApproval"))
	assert.False(t, wire.Ref(nil).Has(""))
}

func TestWireRef_Decodes(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		want     wire.Ref
	}{
		{"plain scalar", `turn/completed`, wire.Ref{"turn/completed"}},
		{"list", "- item/a\n- item/b\n", wire.Ref{"item/a", "item/b"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var ref wire.Ref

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
			var ref wire.Ref
			err := yaml.Unmarshal([]byte(testCase.document), &ref)

			require.Error(t, err)
			var glyph *decode.AlternationGlyphError
			assert.Equal(t, testCase.wantGlyph, errors.As(err, &glyph))
		})
	}
}
