package rig

import (
	"slices"
	"testing"
)

func TestLogLinesRecordsDebugAndWarnSeparately(t *testing.T) {
	log := &logLines{}
	log.Debug("d")
	log.Warn("w")
	if !slices.Equal(log.debug, []string{"d"}) || !slices.Equal(log.warn, []string{"w"}) {
		t.Fatalf("debug = %v, warn = %v", log.debug, log.warn)
	}
}
