package release_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/release"
)

func TestVersion_Compare(t *testing.T) {
	tests := []struct {
		name  string
		left  release.Version
		right release.Version
		want  int
	}{
		{"equal", "1.2.3", "1.2.3", 0},
		{"patch lower", "1.2.3", "1.2.4", -1},
		{"minor higher", "1.3.0", "1.2.9", 1},
		{"major wins over minor", "2.0.0", "1.9.9", 1},
		{"numeric not lexical", "1.10.0", "1.9.0", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.left.Compare(tt.right))
		})
	}
}

func TestVersion_String(t *testing.T) {
	assert.Equal(t, "1.0.0", release.Version("1.0.0").String())
}
