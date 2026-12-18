package template_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestCommandCheckArgs(t *testing.T) {
	command := brokermodel.Command{
		Program:     "tool",
		DenyArgs:    []string{"-c", "--upload-pack", "--exec"},
		AllowConfig: []string{"core.quotePath=false"},
	}
	tests := []struct {
		name    string
		command brokermodel.Command
		args    []string
		want    error
	}{
		{name: "no arguments", command: command},
		{name: "plain arguments", command: command, args: []string{"fetch", "origin"}},
		{name: "exact entry first", command: command, args: []string{"--exec", "x"}, want: fault.ErrInvalid},
		{name: "exact entry later", command: command, args: []string{"fetch", "--exec"}, want: fault.ErrInvalid},
		{name: "entry with value", command: command, args: []string{"fetch", "--upload-pack=evil"}, want: fault.ErrInvalid},
		{name: "short entry with value", command: command, args: []string{"-c=core.quotePath=false"}, want: fault.ErrInvalid},
		{name: "similar prefix", command: command, args: []string{"--upload-packs", "-color"}},
		{name: "allowed config", command: command, args: []string{"-c", "core.quotePath=false", "diff"}},
		{name: "other config", command: command, args: []string{"-c", "core.pager=evil"}, want: fault.ErrInvalid},
		{name: "config without value", command: command, args: []string{"diff", "-c"}, want: fault.ErrInvalid},
		{name: "allowed then denied", command: command, args: []string{"-c", "core.quotePath=false", "-c", "x=y"}, want: fault.ErrInvalid},
		{name: "allow list covers any entry", command: command, args: []string{"--exec", "core.quotePath=false"}},
		{name: "template without deny list", command: brokermodel.Command{Program: "gh"}, args: []string{"-c", "--exec"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := template.CheckArgs(tt.command, tt.args)

			requireValidity(t, err, tt.want)
		})
	}
}

func requireValidity(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}
