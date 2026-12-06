package registry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func holdStart() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

func TestHoldValidate(t *testing.T) {
	const issue = "https://github.com/char2cs/crowbar/issues/1"
	tests := []struct {
		name    string
		hold    registry.Hold
		wantErr error
	}{
		{name: "fourteen days", hold: registry.Hold{ID: "UF-THR-03", Issue: issue, Since: holdStart(), Expires: holdStart().AddDate(0, 0, 14)}},
		{name: "bad id", hold: registry.Hold{ID: "THR-3", Issue: issue, Since: holdStart(), Expires: holdStart().AddDate(0, 0, 1)}, wantErr: scenario.ErrInvalidID},
		{name: "no issue", hold: registry.Hold{ID: "UF-THR-03", Since: holdStart(), Expires: holdStart().AddDate(0, 0, 1)}, wantErr: registry.ErrInvalidIssue},
		{name: "issue is not a link", hold: registry.Hold{ID: "UF-THR-03", Issue: "#12", Since: holdStart(), Expires: holdStart().AddDate(0, 0, 1)}, wantErr: registry.ErrInvalidIssue},
		{name: "fifteen days", hold: registry.Hold{ID: "UF-THR-03", Issue: issue, Since: holdStart(), Expires: holdStart().AddDate(0, 0, 15)}, wantErr: registry.ErrInvalidWindow},
		{name: "no expiry", hold: registry.Hold{ID: "UF-THR-03", Issue: issue, Since: holdStart()}, wantErr: registry.ErrInvalidWindow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.hold.Validate(), tc.wantErr)
		})
	}
}

func TestHoldExpired(t *testing.T) {
	hold := registry.Hold{Expires: holdStart().AddDate(0, 0, 14)}
	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "before", now: holdStart(), want: false},
		{name: "at expiry", now: hold.Expires, want: true},
		{name: "after", now: hold.Expires.Add(time.Hour), want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, hold.Expired(tc.now))
		})
	}
}
