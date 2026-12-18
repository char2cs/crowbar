package refuse_test

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestClassify(t *testing.T) {
	already := refuse.BadPackage{Key: "k", Reason: "r"}
	tests := []struct {
		name string
		err  error
		want refuse.BadPackage
	}{
		{"an empty document", io.EOF, refuse.BadPackage{Key: refuse.KeyDocument, Reason: "the manifest is empty"}},
		{"an already classified error", already, already},
		{"any other error", errors.New("boom"), refuse.BadPackage{Key: refuse.KeyDocument, Reason: "boom"}},
		{"an unknown key", &yaml.TypeError{Errors: []string{"line 3: field bogus not found in type document.Manifest"}}, refuse.BadPackage{Key: "bogus", Reason: "unknown key at line 3"}},
		{"a type error", &yaml.TypeError{Errors: []string{"line 4: cannot unmarshal !!str into int"}}, refuse.BadPackage{Key: "line 4", Reason: "cannot unmarshal !!str into int"}},
		{"a type error without a line", &yaml.TypeError{Errors: []string{"odd"}}, refuse.BadPackage{Key: refuse.KeyDocument, Reason: "odd"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, refuse.Classify(tt.err))
		})
	}
}
