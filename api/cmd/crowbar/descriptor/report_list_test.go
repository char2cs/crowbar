package descriptor

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestReportListOK(t *testing.T) {
	tests := []struct {
		name string
		json string
		want bool
	}{
		{"empty list", `[]`, true},
		{"all ok", `[{"id":"a","findings":[]},{"id":"b","findings":[]}]`, true},
		{"one blocked", `[{"id":"a","findings":[]},{"id":"b","findings":[{"rule":"r","severity":"error"}]}]`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reports reportList
			require.NoError(t, json.Unmarshal([]byte(tt.json), (*[]descriptor.Report)(&reports)))

			assert.Equal(t, tt.want, reports.OK())
		})
	}
}
