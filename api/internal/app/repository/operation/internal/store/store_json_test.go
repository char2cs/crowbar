package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeOptional(t *testing.T) {
	t.Parallel()

	value := 4
	tests := []struct {
		name  string
		value *int
		want  string
	}{
		{name: "absent is empty", want: ""},
		{name: "present is json", value: &value, want: "4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			text, err := encodeOptional(tc.value)

			require.NoError(t, err)
			assert.Equal(t, tc.want, text)
		})
	}
}

func TestDecodeOptional(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		text    string
		want    *int
		wantErr bool
	}{
		{name: "empty is absent", text: ""},
		{name: "json is decoded", text: "4", want: new(4)},
		{name: "invalid json", text: "{", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := decodeOptional[int](tc.text)

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestEncodeRefusesAnUnencodableValue(t *testing.T) {
	t.Parallel()

	_, err := encode(make(chan int))

	assert.Error(t, err)
}
