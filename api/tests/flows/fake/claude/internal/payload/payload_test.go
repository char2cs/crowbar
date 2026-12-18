package payload

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPayloadWith(t *testing.T) {
	tests := []struct {
		name  string
		base  Payload
		extra Payload
		want  Payload
	}{
		{name: "adds", base: Payload{"a": 1}, extra: Payload{"b": 2}, want: Payload{"a": 1, "b": 2}},
		{name: "overrides", base: Payload{"a": 1}, extra: Payload{"a": 3}, want: Payload{"a": 3}},
		{name: "nil extra", base: Payload{"a": 1}, extra: nil, want: Payload{"a": 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.base.With(tc.extra))
		})
	}
}
