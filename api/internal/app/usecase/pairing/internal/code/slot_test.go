package code_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/code"
)

func now() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

func TestClaim(t *testing.T) {
	t.Parallel()
	expires := now().Add(time.Minute)
	tests := []struct {
		name  string
		issue string
		guess string
		at    time.Time
		want  error
	}{
		{name: "matching code", issue: "123456", guess: "123456", at: now()},
		{name: "nothing issued", guess: "123456", at: now(), want: code.ErrNoCode},
		{name: "wrong guess", issue: "123456", guess: "000000", at: now(), want: code.ErrBadCode},
		{name: "expired code", issue: "123456", guess: "123456", at: expires.Add(time.Second), want: code.ErrCodeExpired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var slot code.Slot
			slot.Issue(tc.issue, expires)

			claimed, claimedExpiry, err := slot.Claim(tc.guess, tc.at)

			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.want == nil, claimed == "123456" && claimedExpiry.Equal(expires))
		})
	}
}

func TestClaimIsSingleUse(t *testing.T) {
	t.Parallel()
	var slot code.Slot
	slot.Issue("123456", now().Add(time.Minute))
	_, _, first := slot.Claim("123456", now())

	_, _, second := slot.Claim("123456", now())

	require.NoError(t, first)
	require.ErrorIs(t, second, code.ErrNoCode)
}

func TestRepeatedWrongGuessesBurnTheCode(t *testing.T) {
	t.Parallel()
	var slot code.Slot
	slot.Issue("123456", now().Add(time.Minute))
	for range 10 {
		wrongGuess(t, &slot)
	}

	_, _, err := slot.Claim("123456", now())

	require.ErrorIs(t, err, code.ErrNoCode)
}

func wrongGuess(
	t *testing.T,
	slot *code.Slot,
) {
	t.Helper()
	_, _, err := slot.Claim("000000", now())
	require.ErrorIs(t, err, code.ErrBadCode)
}

func TestRestoreOnlyFillsAnEmptySlot(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		issued string
		want   string
	}{
		{name: "empty slot takes the restored code", want: "654321"},
		{name: "a newer code is kept", issued: "111111", want: "111111"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var slot code.Slot
			slot.Issue(tc.issued, now().Add(time.Minute))

			slot.Restore("654321", now().Add(time.Minute))

			claimed, _, err := slot.Claim(tc.want, now())
			require.NoError(t, err)
			assert.Equal(t, tc.want, claimed)
		})
	}
}

func TestGenerateIssuesSixDigits(t *testing.T) {
	t.Parallel()

	value, err := code.Generate()

	require.NoError(t, err)
	assert.Regexp(t, `^[0-9]{6}$`, value)
}
