package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestSubstitute(t *testing.T) {
	values := map[string]string{"a": "1", "b": "two"}
	tests := []struct {
		name     string
		template string
		want     string
	}{
		{name: "no placeholder", template: "plain", want: "plain"},
		{name: "one placeholder", template: "x{a}y", want: "x1y"},
		{name: "repeated and distinct placeholders", template: "{a}-{b}-{a}", want: "1-two-1"},
		{name: "unknown name becomes empty", template: "[{zzz}]", want: "[]"},
		{name: "unclosed brace is kept verbatim", template: "x{a", want: "x{a"},
		{name: "trailing text after the last placeholder", template: "{a} done", want: "1 done"},
		{name: "empty template", template: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, mapping.Substitute(test.template, values))
		})
	}
}
