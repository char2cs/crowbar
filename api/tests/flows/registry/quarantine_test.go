package registry_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
)

const quarantineSource = `holds:
  - id: UF-THR-03
    issue: https://github.com/char2cs/crowbar/issues/7
    since: 2026-12-01
    expires: 2026-12-10
`

func quarantineStart() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

func loadQuarantine(
	t *testing.T,
	source string,
) registry.Quarantine {
	t.Helper()
	files := fstest.MapFS{"quarantine.yaml": &fstest.MapFile{Data: []byte(source)}}
	held, err := registry.LoadQuarantine(files, "quarantine.yaml")
	require.NoError(t, err)
	return held
}

func TestLoadQuarantine(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "empty", source: "holds: []\n"},
		{name: "one hold", source: quarantineSource},
		{name: "no issue link", source: "holds:\n  - id: UF-THR-03\n    since: 2026-12-01\n    expires: 2026-12-10\n", wantErr: entry.ErrInvalidIssue},
		{name: "more than fourteen days", source: "holds:\n  - id: UF-THR-03\n    issue: https://example.com/issues/1\n    since: 2026-12-01\n    expires: 2027-01-30\n", wantErr: entry.ErrInvalidWindow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"quarantine.yaml": &fstest.MapFile{Data: []byte(tc.source)}}
			_, err := registry.LoadQuarantine(files, "quarantine.yaml")
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestLoadQuarantineMissingFile(t *testing.T) {
	_, err := registry.LoadQuarantine(fstest.MapFS{}, "quarantine.yaml")
	require.Error(t, err)
}

func TestQuarantineCheck(t *testing.T) {
	flows := loadRegistry(t)
	tests := []struct {
		name    string
		source  string
		now     time.Time
		wantErr error
	}{
		{name: "active", source: quarantineSource, now: quarantineStart().AddDate(0, 0, 2)},
		{name: "expired", source: quarantineSource, now: quarantineStart().AddDate(0, 0, 10), wantErr: entry.ErrQuarantineExpired},
		{
			name:    "unknown flow",
			source:  "holds:\n  - id: UF-THR-99\n    issue: https://example.com/issues/1\n    since: 2026-12-01\n    expires: 2026-12-10\n",
			now:     quarantineStart(),
			wantErr: registry.ErrQuarantineUnknownFlow,
		},
		{
			name:    "retired flow",
			source:  "holds:\n  - id: UF-THR-24\n    issue: https://example.com/issues/1\n    since: 2026-12-01\n    expires: 2026-12-10\n",
			now:     quarantineStart(),
			wantErr: registry.ErrQuarantineUnknownFlow,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, loadQuarantine(t, tc.source).Check(flows, tc.now), tc.wantErr)
		})
	}
}

func TestQuarantineContains(t *testing.T) {
	held := loadQuarantine(t, quarantineSource)
	require.True(t, held.Contains("UF-THR-03"))
	require.False(t, held.Contains("UF-GIT-05"))
}

func TestLoadQuarantineRejectsUnknownField(t *testing.T) {
	files := fstest.MapFS{"quarantine.yaml": &fstest.MapFile{Data: []byte("holds:\n  - id: UF-THR-03\n    why: flaky\n")}}
	_, err := registry.LoadQuarantine(files, "quarantine.yaml")
	require.Error(t, err)
}
