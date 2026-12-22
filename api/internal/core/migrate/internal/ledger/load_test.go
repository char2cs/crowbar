package ledger

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
