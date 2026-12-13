package operation_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseDeleteConsent(t *testing.T) {
	keep, discard := operation.KeepWorkAtRisk, operation.DiscardWorkAtRisk
	tests := []struct {
		name    string
		input   string
		want    *operation.DeleteConsent
		wantErr problem.Code
	}{
		{name: "absent means none", input: ""},
		{name: "keep", input: "keep-work-at-risk", want: &keep},
		{name: "discard", input: "discard-work-at-risk", want: &discard},
		{name: "unknown", input: "yes", wantErr: problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { requireParsed(t, tt.input, tt.want, tt.wantErr) })
	}
}

func requireParsed(
	t *testing.T,
	input string,
	want *operation.DeleteConsent,
	wantErr problem.Code,
) {
	t.Helper()
	got, err := operation.ParseDeleteConsent(input)
	if wantErr != "" {
		require.Equal(t, wantErr, problem.CodeOf(err))
		return
	}
	require.NoError(t, err)
	require.Equal(t, want, got)
}
