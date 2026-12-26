package compilecache

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRecordMatches(t *testing.T) {
	code := []byte("compiled")
	rec := newRecord("v1", code)
	tests := []struct {
		name    string
		version string
		code    []byte
		want    bool
	}{
		{name: "same", version: "v1", code: code, want: true},
		{name: "other version", version: "v2", code: code},
		{name: "shorter", version: "v1", code: code[:3]},
		{name: "flipped", version: "v1", code: []byte("compileD")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, rec.matches(tt.version, tt.code))
		})
	}
}

func TestRecordRoundTrip(t *testing.T) {
	rec := newRecord("v1", []byte("compiled"))

	raw, err := rec.encode()
	require.NoError(t, err)
	got, err := decodeRecord(raw)

	require.NoError(t, err)
	require.Equal(t, rec, got)
	_, err = decodeRecord([]byte("not json"))
	require.Error(t, err)
}
