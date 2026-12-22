package redeliver

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCauseKeys(t *testing.T) {
	keys := newCauseKeys("target")

	assert.Equal(t, "target", keys.target)
	assert.Len(t, map[string]struct{}{
		keys.thread:  {},
		keys.folder:  {},
		keys.request: {},
		keys.file:    {},
	}, 4)
}
