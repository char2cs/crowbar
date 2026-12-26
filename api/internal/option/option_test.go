package option_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/option"
)

func TestWithHomeDir(t *testing.T) {
	var config option.Config

	option.WithHomeDir("/srv/crowbar")(&config)

	assert.Equal(t, "/srv/crowbar", config.HomeDir)
}

func TestWithLogRing(t *testing.T) {
	var config option.Config
	ring := logring.New()

	option.WithLogRing(ring)(&config)

	assert.Equal(t, ring, config.Logs)
}
