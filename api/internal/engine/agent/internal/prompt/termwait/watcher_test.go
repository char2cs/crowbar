package termwait_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewWatcher_RolesShareOneState(t *testing.T) {
	w := newTermWorld(t)
	w.showTrust()

	w.wait.Sweep(t.Context())

	assert.True(t, w.wait.Wait(threadID).Waiting)
}
