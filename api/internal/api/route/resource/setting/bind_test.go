package setting

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type rawCase struct {
	name    string
	value   string
	want    string
	wantErr string
}

func TestRawOf(t *testing.T) {
	tests := []rawCase{
		{name: "string is unquoted", value: `"a b"`, want: "a b"},
		{name: "escaped string is decoded", value: `"a\nb"`, want: "a\nb"},
		{name: "number keeps its literal", value: `1.5`, want: "1.5"},
		{name: "boolean keeps its literal", value: `true`, want: "true"},
		{name: "absent value is refused", value: ``, wantErr: "value is required"},
		{name: "null is refused", value: `null`, wantErr: "string, number or boolean"},
		{name: "object is refused", value: `{}`, wantErr: "string, number or boolean"},
		{name: "array is refused", value: `[]`, wantErr: "string, number or boolean"},
		{name: "broken string is refused", value: `"\x"`, wantErr: "not a valid string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRaw(t, tt)
		})
	}
}

func checkRaw(
	t *testing.T,
	tt rawCase,
) {
	t.Helper()
	got, err := rawOf(json.RawMessage(tt.value))
	if tt.wantErr != "" {
		require.ErrorContains(t, err, tt.wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tt.want, got)
}
