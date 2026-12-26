package redact_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/redact"
)

func TestRedactor_Redact(t *testing.T) {
	redactor, err := redact.New()
	require.NoError(t, err)
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "url credentials", args: []string{"https://user:pw@host/repo"}, want: []string{"https://***@host/repo"}},
		{name: "key value secret", args: []string{"token=abc123"}, want: []string{"token=***"}},
		{name: "plain arguments", args: []string{"status", "--short"}, want: []string{"status", "--short"}},
		{name: "no arguments", args: nil, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, redactor.Redact(tt.args))
		})
	}
}
