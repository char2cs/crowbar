package bundle

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPointer_RoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   bundlePointer
	}{
		{name: "current only", in: bundlePointer{current: "1.0.0"}},
		{name: "current and previous", in: bundlePointer{current: "2.0.0", previous: "1.0.0"}},
		{name: "empty", in: bundlePointer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.in, parseBundlePointer(tt.in.encode()))
		})
	}
}

func TestParsePointer_TruncatedFile(t *testing.T) {
	require.Equal(t, bundlePointer{current: "1.0.0"}, parseBundlePointer([]byte("1.0.0")))
}
