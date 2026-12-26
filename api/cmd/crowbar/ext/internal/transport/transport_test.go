package transport

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIsNotRunning(t *testing.T) {
	_, err := Call[any](context.Background(), New(filepath.Join(t.TempDir(), "absent.sock"), time.Second), http.MethodGet, "/x", nil)

	assert.True(t, IsNotRunning(err))
	assert.False(t, IsNotRunning(nil))
}
