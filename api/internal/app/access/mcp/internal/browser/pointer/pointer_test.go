package pointer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser/pointer"
)

func TestParse(t *testing.T) {
	line := `⌖data {"v":1,"tab":"b-1","url":"u","title":"T","kind":"multi","items":[{"tag":"a","name":"One"},{"tag":"b"}]}`

	got, err := pointer.Parse("picked:\n" + line)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, `multi · u · tab b-1 · "T"`, got[0].Summary())
	assert.Equal(t, `a "One"; b`, got[0].ItemLabels())
}

func TestParse_Failures(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr string
	}{
		{name: "no pointer line", text: "nothing", wantErr: "no '⌖data"},
		{name: "not JSON", text: "⌖data {", wantErr: "not valid JSON"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pointer.Parse(tc.text)

			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}
