package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestStoreCommands_RoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   terminal.StoreCommands
		want terminal.StoreCommands
	}{
		{name: "several", in: terminal.StoreCommands{"make", "ls -la"}, want: terminal.StoreCommands{"make", "ls -la"}},
		{name: "empty", in: terminal.StoreCommands{}, want: terminal.StoreCommands{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := tt.in.Value()
			require.NoError(t, err)

			var got terminal.StoreCommands
			require.NoError(t, got.Scan(value))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStoreCommands_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    terminal.StoreCommands
		wantErr bool
	}{
		{name: "bytes", src: []byte(`["a"]`), want: terminal.StoreCommands{"a"}},
		{name: "nil", src: nil, want: nil},
		{name: "unsupported type", src: 7, wantErr: true},
		{name: "bad json", src: "{", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got terminal.StoreCommands

			err := got.Scan(tt.src)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStoreCommands_GormDataType(t *testing.T) {
	assert.Equal(t, "text", terminal.StoreCommands{}.GormDataType())
}
