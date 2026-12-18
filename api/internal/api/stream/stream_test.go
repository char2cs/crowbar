package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream"
)

func TestNewHandlerServesTheHub(t *testing.T) {
	handler := stream.NewHandler(nil)

	assert.NotNil(t, handler)
}
