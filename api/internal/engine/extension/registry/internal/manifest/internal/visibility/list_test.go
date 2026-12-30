package visibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

type listCase struct {
	name string
	yaml string
	want visibility.List
	fail bool
}

func TestListIsOneWordOrAList(t *testing.T) {
	tests := []listCase{
		{name: "one word", yaml: "when: folder", want: visibility.List{"folder"}},
		{name: "a list", yaml: "when: [folder, own-thread]", want: visibility.List{"folder", "own-thread"}},
		{name: "an alias of a list", yaml: "other: &places [thread]\nwhen: *places", want: visibility.List{"thread"}},
		{name: "left out", yaml: "other: 1"},
		{name: "a map", yaml: "when: {a: b}", fail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt listCase) run(
	t *testing.T,
) {
	var got struct {
		Other any             `yaml:"other"`
		When  visibility.List `yaml:"when"`
	}

	err := yaml.Unmarshal([]byte(tt.yaml), &got)

	assert.Equal(t, tt.fail, err != nil)
	if !tt.fail {
		require.Equal(t, tt.want, got.When)
	}
}
