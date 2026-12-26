package registry_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

func TestSystemTimer_FiresAfterDuration(t *testing.T) {
	fired := make(chan struct{})

	registry.SystemTimer(0, func() { close(fired) })

	<-fired
}

func TestSystemTimer_StopCancelsPendingTimer(t *testing.T) {
	timer := registry.SystemTimer(time.Hour, func() { t.Error("fired after stop") })

	assert.True(t, timer.Stop())
}
