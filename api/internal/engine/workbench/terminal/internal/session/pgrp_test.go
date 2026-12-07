package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPtyForegroundPgid(t *testing.T) {
	t.Run("a closed fd reports the ioctl error", func(t *testing.T) {
		f := closedFile(t)

		_, err := ptyForegroundPgid(f.Fd())

		require.Error(t, err)
	})

	t.Run("a live session's pty reports a positive group", func(t *testing.T) {
		s, err := newTestSession(t, "sid-pgrp", t.TempDir())
		require.NoError(t, err)
		t.Cleanup(s.Kill)

		pgid, err := ptyForegroundPgid(s.ptmx.Fd())

		require.NoError(t, err)
		assert.Positive(t, pgid)
	})
}
