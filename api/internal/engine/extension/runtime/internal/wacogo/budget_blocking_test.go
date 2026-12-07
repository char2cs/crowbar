package wacogo

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsBlockingImport(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"process.run", true},
		{"process.read", true},
		{"process.wait", true},
		{"net.fetch", true},
		{"secret.get", true},
		{"secret.set", true},
		{"fs.read", true},
		{"fs.write", true},
		{"clock.wait", true},
		{"storage.get", false},
		{"folders.upsert", false},
		{"secret.delete", false},
		{"fs.list", false},
		{"", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, isBlockingImport(test.name))
		})
	}
}
