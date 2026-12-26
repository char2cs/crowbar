package space_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

func TestThreadBody(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		prompt string
		want   map[string]string
	}{
		{name: "a bare thread", want: map[string]string{"id": "t1", "surface": "chat"}},
		{
			name: "a prompted thread in a folder", folder: "f1", prompt: "hello",
			want: map[string]string{"id": "t1", "surface": "chat", "folder": "f1", "prompt": "hello"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, space.ThreadBody("t1", tt.folder, tt.prompt))
		})
	}
}
