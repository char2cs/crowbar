package ledgercorpus_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func matchAll(slog.Record) bool {
	return true
}

func TestCapture_KeepsTheRecordsThatMatch(t *testing.T) {
	log, got := ledgercorpus.Capture(matchAll)

	log.With("a", 1).WithGroup("g").Info("hello")

	require.Len(t, *got, 1)
	assert.Equal(t, "hello", (*got)[0].Message)
}
