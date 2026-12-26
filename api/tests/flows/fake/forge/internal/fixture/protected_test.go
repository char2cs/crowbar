package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProtectedOrDefault(t *testing.T) {
	tests := []struct {
		name     string
		branches []string
		want     string
	}{
		{name: "absent", want: "main"},
		{name: "listed", branches: []string{"main", "release/1.0"}, want: "main\nrelease/1.0"},
		{name: "explicitly empty", branches: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ProtectedOrDefault(tt.branches))
		})
	}
}
