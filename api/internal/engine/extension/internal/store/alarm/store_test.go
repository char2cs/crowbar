package alarm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
)

func TestNew_TheWriterAndTheReaderShareOneBook(t *testing.T) {
	writer, reader := alarm.New(newCounted())

	require.NoError(t, writer.Put(t.Context(), record("a", "1")))

	held, err := reader.All(t.Context())
	require.NoError(t, err)
	assert.Len(t, held, 1)
}
