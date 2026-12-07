package broker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestCheckProgram(t *testing.T) {
	tests := []struct {
		name    string
		program string
		wantErr bool
	}{
		{name: "bare name", program: "git"},
		{name: "path", program: "/usr/bin/git", wantErr: true},
		{name: "empty", program: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantErr, broker.CheckProgram(broker.Command{Program: tt.program}) != nil)
		})
	}
}
