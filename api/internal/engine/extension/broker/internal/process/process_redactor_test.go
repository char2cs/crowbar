package process_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type redactCase struct {
	name   string
	arg    string
	want   string
	secret string
}

func checkRedaction(
	t *testing.T,
	tt redactCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `exit 0`, tt.arg))
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)

	logged := attributes(nextRecord(t, fx))["arguments"].String()
	require.Contains(t, logged, tt.want)
	if tt.secret != "" {
		require.NotContains(t, logged, tt.secret)
	}
}

func TestLogRedactsSecrets(t *testing.T) {
	tests := []redactCase{
		{name: "github token", arg: "ghp_abcdefghijklmnopqrstuvwxyz0123", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "gitlab token", arg: "glpat-abcdefghijklmnopqrstuvwxyz", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "url credentials", arg: "https://user:hunter2@example.com/repo.git", want: "https://***@example.com/repo.git", secret: "hunter2"},
		{name: "authorization header", arg: "Authorization: Bearer abc123", want: "Authorization: ***", secret: "abc123"},
		{name: "token assignment", arg: "token=abc123", want: "token=***", secret: "abc123"},
		{name: "plain", arg: "fetch", want: "fetch"},
		{name: "url without credentials", arg: "https://example.com/a:b@c", want: "https://example.com/a:b@c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkRedaction(t, tt) })
	}
}
