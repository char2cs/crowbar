package trust_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
)

func TestGranted_AllowsEveryPathOrNone(t *testing.T) {
	tests := []struct {
		name    string
		granted trust.Granted
		want    bool
	}{
		{"granted", true, true},
		{"not granted", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.granted.Allows("/any/path"))
		})
	}
}
