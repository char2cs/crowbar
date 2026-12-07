package command

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestWriterIdle_ReportsNoThreadWorking(t *testing.T) {
	for _, thread := range []domain.ThreadID{"", "t1", "t2"} {
		assert.False(t, writerIdle(nobodyWorking).IsWorking(thread), thread)
	}
}
