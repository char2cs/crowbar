package rig

import (
	"slices"
	"testing"
)

func TestSilentLoggerRecordsWarnings(t *testing.T) {
	log := &silentLogger{}
	log.Warn("w")
	if !slices.Equal(log.warnings, []string{"w"}) {
		t.Fatalf("warnings = %v", log.warnings)
	}
}
