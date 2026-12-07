package template_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/template"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestCommandCheckProgram(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    error
	}{
		{name: "bare name", program: "git"},
		{name: "dashed name", program: "git-lfs"},
		{name: "empty", program: "", want: model.ErrInvalid},
		{name: "current dir", program: ".", want: model.ErrInvalid},
		{name: "parent dir", program: "..", want: model.ErrInvalid},
		{name: "relative path", program: "./git", want: model.ErrInvalid},
		{name: "absolute path", program: "/tmp/x", want: model.ErrInvalid},
		{name: "nested path", program: "bin/git", want: model.ErrInvalid},
		{name: "padded", program: " git", want: model.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := template.Command{Program: tt.program}.CheckProgram()

			requireProgramValidity(t, err, tt.want)
		})
	}
}

func requireProgramValidity(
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
	require.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}
