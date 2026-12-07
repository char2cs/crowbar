package watch_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

func TestSystemTimer_FiresAfterDuration(t *testing.T) {
	fired := make(chan struct{})

	watch.SystemTimer(0, func() { close(fired) })

	<-fired
}

func TestSystemTimer_StopCancelsPendingTimer(t *testing.T) {
	timer := watch.SystemTimer(time.Hour, func() { t.Error("fired after stop") })

	assert.True(t, timer.Stop())
}
