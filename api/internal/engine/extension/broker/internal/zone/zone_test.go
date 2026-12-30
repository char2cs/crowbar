package zone_test

import (
	_ "embed"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/zone"
)

//go:embed testdata/berlin.tzif
var berlin []byte

//go:embed testdata/tokyo.tzif
var tokyo []byte

func installed(
	t *testing.T,
	data []byte,
) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "localtime")
	require.NoError(t, os.WriteFile(file, data, 0o600))
	return file
}

func opened(
	t *testing.T,
	file string,
) zone.Zone {
	t.Helper()
	local, err := zone.New(t.Context(), file, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return local
}

func resolved(
	t *testing.T,
	local zone.Zone,
	wall string,
) string {
	t.Helper()
	moment, err := local.Resolve(wall)
	require.NoError(t, err)
	return moment.UTC().Format(time.RFC3339)
}

func TestNew_ResolvesATimeOnTheWall(t *testing.T) {
	tests := []struct {
		name string
		wall string
		want string
	}{
		{"in winter", "2026-12-31T09:00", "2026-12-31T08:00:00Z"},
		{"in summer", "2026-07-01T09:00", "2026-07-01T07:00:00Z"},
		{"just before summer time begins", "2026-03-29T01:59", "2026-03-29T00:59:00Z"},
		{"at the start of the gap", "2026-03-29T02:00", "2026-03-29T01:00:00Z"},
		{"inside the gap, when the clock jumps", "2026-03-29T02:30", "2026-03-29T01:00:00Z"},
		{"at the end of the gap", "2026-03-29T03:00", "2026-03-29T01:00:00Z"},
		{"just after the gap", "2026-03-29T03:01", "2026-03-29T01:01:00Z"},
		{"inside the overlap, the first time", "2026-10-25T02:30", "2026-10-25T00:30:00Z"},
		{"at the end of the overlap", "2026-10-25T03:00", "2026-10-25T02:00:00Z"},
		{"at the last new year of the listed changes", "2037-12-31T23:30", "2037-12-31T22:30:00Z"},
		{"in a year only the rule covers", "2090-03-26T02:30", "2090-03-26T01:00:00Z"},
		{"at a new year only the rule covers", "2090-12-31T23:59", "2090-12-31T22:59:00Z"},
	}
	local := opened(t, installed(t, berlin))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolved(t, local, tt.wall))
		})
	}
}

func TestNew_RefusesWhatIsNotATimeOnTheWall(t *testing.T) {
	tests := []struct {
		name string
		wall string
	}{
		{"nothing", ""},
		{"a date alone", "2026-12-31"},
		{"with seconds", "2026-12-31T09:00:00"},
		{"with a zone", "2026-12-31T09:00Z"},
		{"a day that does not exist", "2026-02-30T09:00"},
	}
	local := opened(t, installed(t, berlin))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := local.Resolve(tt.wall)

			assert.Error(t, err)
		})
	}
}

func TestNew_SaysWhatTheWallShows(t *testing.T) {
	local := opened(t, installed(t, berlin))

	got := local.Wall(time.Date(2026, time.July, 1, 7, 0, 59, 0, time.UTC))

	assert.Equal(t, "2026-07-01T09:00", got)
}

func TestNew_WithoutAZoneFileIsUTC(t *testing.T) {
	local := opened(t, filepath.Join(t.TempDir(), "localtime"))

	assert.Equal(t, "2026-12-31T09:00:00Z", resolved(t, local, "2026-12-31T09:00"))
}

func noZone(t *testing.T) string {
	t.Helper()
	return installed(t, []byte("no zone"))
}

func unreadable(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

func nowhere(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "gone", "localtime")
}

func TestNew_Refuses(t *testing.T) {
	tests := []struct {
		name string
		file func(*testing.T) string
	}{
		{"a file that is no zone", noZone},
		{"a file that cannot be read", unreadable},
		{"a directory that is not there", nowhere},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := zone.New(t.Context(), tt.file(t), slog.New(slog.DiscardHandler))

			assert.Error(t, err)
		})
	}
}

func writtenOver(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(file, tokyo, 0o600))
}

func replacedByAFile(
	t *testing.T,
	file string,
) {
	t.Helper()
	require.NoError(t, os.Rename(installed(t, tokyo), file))
}

func replacedByALink(
	t *testing.T,
	file string,
) {
	t.Helper()
	link := file + ".new"
	require.NoError(t, os.Symlink(installed(t, tokyo), link))
	require.NoError(t, os.Rename(link, file))
}

func TestNew_AChangedZoneChangesTheAnswer(t *testing.T) {
	tests := []struct {
		name   string
		change func(*testing.T, string)
	}{
		{"written in place", writtenOver},
		{"replaced by another file", replacedByAFile},
		{"replaced by a link", replacedByALink},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := installed(t, berlin)
			local := opened(t, file)

			tt.change(t, file)
			<-local.Changed()

			assert.Equal(t, "2026-12-31T00:00:00Z", resolved(t, local, "2026-12-31T09:00"))
		})
	}
}

func TestNew_AZoneFileThatAppearsLaterIsFollowed(t *testing.T) {
	file := filepath.Join(t.TempDir(), "localtime")
	local := opened(t, file)

	require.NoError(t, os.Rename(installed(t, tokyo), file))
	<-local.Changed()

	assert.Equal(t, "2026-12-31T00:00:00Z", resolved(t, local, "2026-12-31T09:00"))
}
