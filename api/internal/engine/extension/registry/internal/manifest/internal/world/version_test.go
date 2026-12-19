package world_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name string
		text string
		ok   bool
	}{
		{"three parts", "1.2.3", true},
		{"two parts", "1.2", false},
		{"four parts", "1.2.3.4", false},
		{"not numeric", "1.x.3", false},
		{"empty part", "1..3", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := world.ParseVersion(tt.text)

			assert.Equal(t, tt.ok, ok)
		})
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name  string
		left  string
		right string
		want  int
	}{
		{"equal", "1.2.3", "1.2.3", 0},
		{"major decides", "2.0.0", "1.9.9", 1},
		{"minor decides", "1.1.0", "1.2.0", -1},
		{"patch decides", "1.2.4", "1.2.3", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left, _ := world.ParseVersion(tt.left)
			right, _ := world.ParseVersion(tt.right)

			assert.Equal(t, tt.want, world.Compare(left, right))
		})
	}
}
