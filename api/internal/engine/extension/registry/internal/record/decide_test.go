package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func candidate(
	version record.Version,
	digest string,
) record.Candidate {
	return record.Candidate{
		ID:      "quill",
		Release: record.Release{Version: version, Digest: digest},
		Compat:  record.CompatSupported,
	}
}

func installedAt(
	version record.Version,
) *record.Record {
	installed := record.New(candidate(version, "a"))
	return &installed
}

func assertDecision(
	t *testing.T,
	got record.Outcome,
	err error,
	want record.Outcome,
	wantErr error,
	wantExit int,
) {
	t.Helper()
	if wantErr == nil {
		require.NoError(t, err)
		assert.Equal(t, want, got)
		return
	}
	require.ErrorIs(t, err, wantErr)
	var exiter interface{ Exit() int }
	require.ErrorAs(t, err, &exiter)
	assert.Equal(t, wantExit, exiter.Exit())
}

func TestDecide(t *testing.T) {
	newer := candidate("1.0.0", "a")
	newer.Compat = record.CompatNeedsNewer
	bundled := candidate("1.0.0", "a")
	bundled.ID = record.ReservedID
	failed := record.Failed("quill", "boom")

	tests := []struct {
		name      string
		installed *record.Record
		offered   record.Candidate
		want      record.Outcome
		wantErr   error
		wantExit  int
	}{
		{"fresh install", nil, candidate("1.0.0", "a"), record.OutcomeInstall, nil, 0},
		{"after a failed queue", &failed, candidate("1.0.0", "a"), record.OutcomeInstall, nil, 0},
		{"same everything", installedAt("1.0.0"), candidate("1.0.0", "a"), record.OutcomeAlreadyInstalled, nil, 0},
		{"same version other digest", installedAt("1.0.0"), candidate("1.0.0", "b"), "", record.ErrDigestMismatch, record.ExitDigestMismatch},
		{"lower version", installedAt("1.1.0"), candidate("1.0.0", "b"), "", record.ErrDowngrade, record.ExitDowngrade},
		{"higher version", installedAt("1.0.0"), candidate("1.0.1", "b"), record.OutcomeUpdate, nil, 0},
		{"reserved id", nil, bundled, "", record.ErrReserved, record.ExitReserved},
		{"newer world", installedAt("1.0.0"), newer, "", record.ErrNeedsNewer, record.ExitNeedsNewer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := record.Decide(tt.installed, tt.offered)

			assertDecision(t, got, err, tt.want, tt.wantErr, tt.wantExit)
		})
	}
}
