package script

import (
	"slices"
	"testing"
)

func TestLogLinesRecordsDebugAndWarnSeparately(t *testing.T) {
	log := &Log{}
	log.Debug("d")
	log.Warn("w")
	if !slices.Equal(log.Debugged, []string{"d"}) || !slices.Equal(log.Warned, []string{"w"}) {
		t.Fatalf("Debugged = %v, Warned = %v", log.Debugged, log.Warned)
	}
}
