package health_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"

	"github.com/stretchr/testify/require"
)

func verdictOf(
	t *testing.T,
	body string,
) (
	verdict error,
	settled bool,
) {
	t.Helper()
	var report health.HealthReport
	require.NoError(t, json.Unmarshal([]byte(body), &report))
	return report.Verdict()
}

func TestHealthReportVerdict(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantSettled bool
		wantErr     error
		wantMessage string
	}{
		{name: "ok", body: `{"data":{"status":"ok"}}`, wantSettled: true},
		{name: "migrating", body: `{"data":{"status":"migrating"}}`},
		{name: "empty", body: `{}`},
		{
			name:        "halted with reason",
			body:        `{"data":{"status":"halted","detail":{"message":"ledger newer"}}}`,
			wantSettled: true,
			wantErr:     health.ErrHalted,
			wantMessage: "ledger newer",
		},
		{
			name:        "halted without reason",
			body:        `{"data":{"status":"halted"}}`,
			wantSettled: true,
			wantErr:     health.ErrHalted,
			wantMessage: "no reason given",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verdict, settled := verdictOf(t, tc.body)
			require.Equal(t, tc.wantSettled, settled)
			require.ErrorIs(t, verdict, tc.wantErr)
			require.Equal(t, tc.wantMessage, messageOf(verdict))
		})
	}
}

func messageOf(
	err error,
) string {
	var halted *health.HaltedError
	if !errors.As(err, &halted) {
		return ""
	}
	return halted.Message
}
