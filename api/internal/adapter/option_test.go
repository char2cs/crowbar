package adapter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func clockAt() time.Time {
	return time.Unix(42, 0)
}

func TestOptions(t *testing.T) {
	cfg := adapterOpts{}

	WithHomeDir("/home/x")(&cfg)
	WithClock(clockAt)(&cfg)
	WithCommitHook(func(string) {})(&cfg)

	assert.Equal(t, "/home/x", cfg.homeDir)
	assert.Equal(t, time.Unix(42, 0), cfg.clock())
	assert.NotNil(t, cfg.commitHook)
}
