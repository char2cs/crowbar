package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidStepName(t *testing.T) {
	cases := []struct {
		name string
		step string
		want bool
	}{
		{name: "lowercase letters", step: "move", want: true},
		{name: "digits and dashes after the first letter", step: "move-2-x", want: true},
		{name: "a single letter", step: "a", want: true},
		{name: "empty", step: ""},
		{name: "a leading digit", step: "1st"},
		{name: "a leading dash", step: "-a"},
		{name: "an uppercase letter", step: "aB"},
		{name: "an underscore", step: "a_b"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, validStepName(tc.step))
		})
	}
}
