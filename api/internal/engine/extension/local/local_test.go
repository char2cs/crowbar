package local_test

import (
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

func TestNew(t *testing.T) {
	opened := local.New(t.TempDir(), "", slog.New(slog.NewTextHandler(io.Discard, nil)))

	assert.NotNil(t, opened)
	assert.NotNil(t, opened)
	assert.NotNil(t, opened)
}
