package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
)

func TestThreadID_String(t *testing.T) {
	assert.Equal(t, "t1", thread.ID("t1").String())
}
