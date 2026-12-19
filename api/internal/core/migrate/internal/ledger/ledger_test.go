package ledger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func ledgerEpoch() time.Time {
	return time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC)
}

func minute(
	n int,
) time.Time {
	return ledgerEpoch().Add(time.Duration(n) * time.Minute)
}

func intPtr(
	v int,
) *int {
	return &v
}

func fixedClock() time.Time {
	return ledgerEpoch()
}

func ledgerPathIn(
	tb testing.TB,
) string {
	tb.Helper()
	return filepath.Join(testutil.FixtureHome(tb).MigrateDir(), fileName)
}

func writeRawLedger(
	tb testing.TB,
	path string,
	content string,
) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(tb, os.WriteFile(path, []byte(content), 0o600))
}

func readRawLedger(
	tb testing.TB,
	path string,
) string {
	tb.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(tb, err)
	return string(raw)
}

func appendRaw(
	tb testing.TB,
	path string,
	content string,
) {
	tb.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	require.NoError(tb, err)
	_, writeErr := file.WriteString(content)
	require.NoError(tb, writeErr)
	require.NoError(tb, file.Close())
}

func jsonLine(
	tb testing.TB,
	r Record,
) string {
	tb.Helper()
	r.V = 1
	line, err := json.Marshal(r)
	require.NoError(tb, err)
	return string(line) + "\n"
}

func appendAll(
	tb testing.TB,
	l *Ledger,
	records ...Record,
) {
	tb.Helper()
	for _, r := range records {
		require.NoError(tb, l.Append(r))
	}
}

func TestLedger_AppendThenReadBack(t *testing.T) {
	path := ledgerPathIn(t)
	l, err := Open(path)
	require.NoError(t, err)
	records := []Record{
		{Kind: "run.start", At: minute(0), Run: "r1", Version: "0.9.0", From: intPtr(0), Pending: []int{1, 2}},
		{Kind: "step.start", At: minute(1), Run: "r1", Step: 1, Name: "a", Phase: "pre-open"},
		{Kind: "step.done", At: minute(2), Run: "r1", Step: 1, Name: "a", Outcome: "applied", Counts: count.Counts{"files": 4}},
		{Kind: "step.start", At: minute(3), Run: "r1", Step: 2, Name: "b", Phase: "pre-open"},
		{Kind: "checkpoint", At: minute(4), Run: "r1", Step: 2, Name: "b", Key: "k", Counts: count.Counts{"files": 2}},
		{Kind: "step.done", At: minute(5), Run: "r1", Step: 2, Name: "b", Outcome: "applied", Counts: count.Counts{"files": 3, "links": 1}},
		{Kind: "run.end", At: minute(6), Run: "r1", To: intPtr(1), Outcome: "completed"},
	}
	want := make([]Record, len(records))
	for i, r := range records {
		want[i] = r
		want[i].V = 1
	}

	appendAll(t, l, records...)
	assert.Equal(t, want, l.records, "append keeps the live view current")
	require.NoError(t, l.Close())

	got, err := Read(path)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestLedger_TornFinalLineIsIgnoredAndTruncated(t *testing.T) {
	first := Record{Kind: "run.start", At: minute(0), Run: "r1"}
	second := Record{Kind: "step.start", At: minute(1), Run: "r1", Step: 1, Name: "a"}
	third := Record{Kind: "step.done", At: minute(2), Run: "r1", Step: 1, Name: "a", Outcome: "applied"}
	intact := jsonLine(t, first) + jsonLine(t, second)
	tails := []struct {
		name string
		tail string
	}{
		{name: "cut mid-record", tail: `{"v":1,"kind":"ste`},
		{name: "complete record missing only its newline", tail: strings.TrimSuffix(jsonLine(t, third), "\n")},
	}
	for _, tc := range tails {
		t.Run(tc.name, func(t *testing.T) {
			path := ledgerPathIn(t)
			torn := intact + tc.tail
			writeRawLedger(t, path, torn)

			records, err := Read(path)
			require.NoError(t, err)
			assert.Len(t, records, 2)
			assert.Equal(t, torn, readRawLedger(t, path), "the read path never repairs")

			l, err := Open(path)
			require.NoError(t, err)
			assert.Len(t, l.records, 2)
			require.NoError(t, l.Append(third))
			require.NoError(t, l.Close())

			content := readRawLedger(t, path)
			assert.Equal(t, intact+jsonLine(t, third), content)
			requireValidLines(t, content)
		})
	}
}

func TestLedger_TornOnlyLineLeavesAnEmptyLedger(t *testing.T) {
	path := ledgerPathIn(t)
	writeRawLedger(t, path, `{"v":1,"kind":"run.st`)

	l, err := Open(path)

	require.NoError(t, err)
	assert.Empty(t, l.records)
	require.NoError(t, l.Close())
	assert.Empty(t, readRawLedger(t, path))
}

func TestLedger_CorruptLinesAreAnError(t *testing.T) {
	good := jsonLine(t, Record{Kind: "run.start", At: minute(0), Run: "r1"})
	cases := []struct {
		name    string
		content string
	}{
		{name: "garbage between good lines", content: good + "garbage\n" + good},
		{name: "garbage final line that ends in a newline", content: good + "garbage\n"},
		{name: "blank line between good lines", content: good + "\n" + good},
		{name: "garbage before a torn tail", content: good + "garbage\n" + `{"v":1,"ki`},
		{name: "terminated line with no kind", content: good + "{}\n"},
		{name: "terminated null line", content: good + "null\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := ledgerPathIn(t)
			writeRawLedger(t, path, tc.content)

			_, readErr := Read(path)
			l, openErr := Open(path)

			require.ErrorIs(t, readErr, errCorrupt)
			require.ErrorIs(t, openErr, errCorrupt)
			assert.Nil(t, l)
			assert.Equal(t, tc.content, readRawLedger(t, path), "corruption is reported, never repaired")
		})
	}
}

func TestLedger_AbsentFileIsEmpty(t *testing.T) {
	path := ledgerPathIn(t)

	records, err := Read(path)

	require.NoError(t, err)
	assert.Empty(t, records)
	assert.NoDirExists(t, filepath.Dir(path), "the read path creates nothing")
}

func TestLedger_ZeroByteFileIsEmpty(t *testing.T) {
	path := ledgerPathIn(t)
	writeRawLedger(t, path, "")

	records, err := Read(path)
	require.NoError(t, err)
	assert.Empty(t, records)

	l, err := Open(path)
	require.NoError(t, err)
	assert.Empty(t, l.records)
	require.NoError(t, l.Append(Record{Kind: "run.start", At: minute(0), Run: "r1"}))
	require.NoError(t, l.Close())
	assert.Equal(t, jsonLine(t, Record{Kind: "run.start", At: minute(0), Run: "r1"}), readRawLedger(t, path))
}

func TestLedger_OpenCreatesAPrivateLedger(t *testing.T) {
	path := ledgerPathIn(t)

	l, err := Open(path)

	require.NoError(t, err)
	assert.Empty(t, l.records)
	require.NoError(t, l.Append(Record{Kind: "run.start", At: minute(0), Run: "r1"}))
	require.NoError(t, l.Close())
	reopened, err := Open(path)
	require.NoError(t, err)
	assert.Len(t, reopened.records, 1, "an existing ledger is read, not replaced")
	require.NoError(t, reopened.Close())
	if runtime.GOOS != "windows" {
		fileInfo, err := os.Stat(path)
		require.NoError(t, err)
		assert.Zero(t, fileInfo.Mode().Perm()&^0o600)
		dirInfo, err := os.Stat(filepath.Dir(path))
		require.NoError(t, err)
		assert.Zero(t, dirInfo.Mode().Perm()&^0o700)
	}
}

func TestLedger_CloseIsIdempotentAndEndsAppends(t *testing.T) {
	l, err := Open(ledgerPathIn(t))
	require.NoError(t, err)

	require.NoError(t, l.Close())
	require.NoError(t, l.Close())

	require.ErrorContains(t, l.Append(Record{Kind: "run.start", Run: "r1"}), "migrate: ledger:")
	assert.Empty(t, l.records, "a failed append is not remembered")
}

func TestLedger_AppendStoresACopyOfTheRecord(t *testing.T) {
	l, err := Open(ledgerPathIn(t))
	require.NoError(t, err)
	counts, pending, from := count.Counts{"n": 1}, []int{1, 2}, 3

	require.NoError(t, l.Append(Record{Kind: "run.start", Run: "r1", Counts: counts, Pending: pending, From: &from}))
	counts["n"], pending[0], from = 99, 99, 99

	got := l.records[0]
	assert.Equal(t, count.Counts{"n": 1}, got.Counts, "the view holds what is on disk, not the caller's map")
	assert.Equal(t, []int{1, 2}, got.Pending)
	assert.Equal(t, 3, *got.From)
	require.NoError(t, l.Close())
}

func TestLedger_AppendRefusesARecordWithoutAKind(t *testing.T) {
	path := ledgerPathIn(t)
	l, err := Open(path)
	require.NoError(t, err)

	require.ErrorContains(t, l.Append(Record{Run: "r1"}), "no kind")

	assert.Empty(t, l.records)
	assert.Empty(t, readRawLedger(t, path), "a record that would read back as corrupt is never written")
	require.NoError(t, l.Append(Record{Kind: "run.start", Run: "r1"}), "a refused record does not poison the ledger")
	require.NoError(t, l.Close())
}

func TestLedger_FailedAppendPoisonsTheLedger(t *testing.T) {
	path := ledgerPathIn(t)
	start := Record{Kind: "run.start", At: minute(0), Run: "r1"}
	l, err := Open(path)
	require.NoError(t, err)
	require.NoError(t, l.Append(start))
	require.NoError(t, l.file.Close())
	require.Error(t, l.Append(Record{Kind: "step.start", Run: "r1"}), "writing to a dead descriptor fails")
	appendRaw(t, path, `{"v":1,"kind":"step.st`)
	before := readRawLedger(t, path)
	fresh, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	require.NoError(t, err)
	l.file = fresh

	err = l.Append(Record{Kind: "run.end", Run: "r1", Outcome: "failed"})

	require.Error(t, err, "a ledger whose write failed refuses every later append")
	assert.Equal(t, before, readRawLedger(t, path), "nothing may fuse onto the fragment a failed write left")
	assert.Len(t, l.records, 1)
	require.NoError(t, fresh.Close())

	reopened, err := Open(path)

	require.NoError(t, err, "the fragment is an unterminated tail, so the next boot repairs it")
	assert.Equal(t, jsonLine(t, start), readRawLedger(t, path))
	assert.Len(t, reopened.records, 1)
	require.NoError(t, reopened.Append(Record{Kind: "run.end", Run: "r1", Outcome: "interrupted"}))
	require.NoError(t, reopened.Close())
}

func requireValidLines(
	t *testing.T,
	content string,
) {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSuffix(content, "\n"), "\n") {
		assert.True(t, json.Valid([]byte(line)), "every line parses: %q", line)
	}
}
