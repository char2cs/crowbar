package profile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommands_RoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   Commands
		want Commands
	}{
		{name: "several", in: Commands{"make", "ls -la"}, want: Commands{"make", "ls -la"}},
		{name: "empty", in: Commands{}, want: Commands{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := tt.in.Value()
			require.NoError(t, err)

			var got Commands
			require.NoError(t, got.Scan(value))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCommands_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    Commands
		wantErr bool
	}{
		{name: "bytes", src: []byte(`["a"]`), want: Commands{"a"}},
		{name: "nil", src: nil, want: nil},
		{name: "unsupported type", src: 7, wantErr: true},
		{name: "bad json", src: "{", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Commands

			err := got.Scan(tt.src)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCommands_GormDataType(t *testing.T) {
	assert.Equal(t, "text", Commands{}.GormDataType())
}
