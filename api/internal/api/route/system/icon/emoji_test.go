package icon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func TestIsSingleEmoji(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "empty", in: "", want: false},
		{name: "ascii letter", in: "a", want: false},
		{name: "two letters", in: "ab", want: false},
		{name: "single emoji", in: "😀", want: true},
		{name: "two emoji", in: "😀😀", want: false},
		{name: "flag is one grapheme", in: "🇺🇸", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, icon.IsSingleEmoji(tt.in))
		})
	}
}
