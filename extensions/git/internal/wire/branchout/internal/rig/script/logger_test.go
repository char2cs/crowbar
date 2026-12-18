package script

import (
	"slices"
	"testing"
)

func TestSilentLoggerRecordsWarnings(t *testing.T) {
	log := &Logger{}
	log.Warn("w")
	if !slices.Equal(log.Warnings, []string{"w"}) {
		t.Fatalf("warnings = %v", log.Warnings)
	}
}
