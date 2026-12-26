package scenario_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestScanRejections(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "sleep step does not exist", source: replaceIn(t, "  - key: mod+n\n", "  - sleep: 1s\n"), wantErr: anyFailure{}},
		{name: "step in given", source: replaceIn(t, "  - space: main\n", "  - post: {action: thread.send}\n"), wantErr: scenario.ErrStepInGiven},
		{name: "store in then", source: replaceIn(t, "  - stream: turn.finished\n", "  - store: {table: threads}\n"), wantErr: scenario.ErrStoreInThen},
		{name: "database file in then", source: replaceIn(t, "path: README.md", "path: agents.db"), wantErr: scenario.ErrStoreInThen},
		{name: "internal path in then", source: replaceIn(t, "contains: hello", "contains: api/internal/engine"), wantErr: scenario.ErrInternalInThen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte(tc.source))
			requireOutcome(t, err, tc.wantErr)
		})
	}
}
