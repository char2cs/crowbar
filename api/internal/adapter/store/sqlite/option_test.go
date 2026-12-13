package sqlite

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigOf(
	t *testing.T,
) {
	var seen string

	cfg := configOf([]Option{WithCommitHook(func(fact string) { seen = fact })})
	cfg.commitHook("x")

	assert.Equal(t, "x", seen)
	assert.Nil(t, configOf(nil).commitHook)
}
