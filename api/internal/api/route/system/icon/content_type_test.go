package icon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func TestContentType(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "png is sniffed", data: pngBytes(), want: "image/png"},
		{name: "svg markup is svg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), want: "image/svg+xml"},
		{name: "plain text stays text", data: []byte("hello"), want: "text/plain; charset=utf-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, icon.ContentType(tt.data))
		})
	}
}
