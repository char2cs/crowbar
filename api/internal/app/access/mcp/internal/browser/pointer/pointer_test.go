package pointer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser/pointer"
)

func assertPointer(
	t *testing.T,
	got []pointer.Pointer,
	summary string,
	labels string,
) {
	t.Helper()
	require.Len(t, got, 1)
	assert.Equal(t, summary, got[0].Summary())
	assert.Equal(t, labels, got[0].ItemLabels())
}

func TestParse(t *testing.T) {
	line := `⌖data {"v":1,"tab":"b-1","url":"u","title":"T","kind":"multi","items":[{"tag":"a","name":"One"},{"tag":"b"}]}`
	tests := []struct {
		name    string
		text    string
		summary string
		labels  string
		wantErr string
	}{
		{name: "a pointer line", text: "picked:\n" + line, summary: `multi · u · tab b-1 · "T"`, labels: `a "One"; b`},
		{name: "no pointer line", text: "nothing", wantErr: "no '⌖data"},
		{name: "not JSON", text: "⌖data {", wantErr: "not valid JSON"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pointer.Parse(tc.text)

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
			}
			if tc.wantErr == "" {
				require.NoError(t, err)
				assertPointer(t, got, tc.summary, tc.labels)
			}
		})
	}
}
