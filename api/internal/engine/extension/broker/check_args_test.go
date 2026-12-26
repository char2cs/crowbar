package broker_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestCheckArgs(t *testing.T) {
	command := launch.Command{
		Program:     "git",
		DenyArgs:    []string{"-c"},
		AllowConfig: []string{"core.quotePath=false"},
	}
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "denied argument", args: []string{"-c", "alias.x=!sh"}, wantErr: true},
		{name: "allowed config", args: []string{"-c", "core.quotePath=false"}},
		{name: "no arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantErr, broker.CheckArgs(command, tt.args) != nil)
		})
	}
}
