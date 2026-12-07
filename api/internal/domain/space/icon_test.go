package space

import (
	"testing"
)

func TestIconStates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		icon Icon
		want Icon
	}{
		{name: "emoji", icon: Icon{Emoji: "🚀"}, want: Icon{Emoji: "🚀"}},
		{name: "image version", icon: Icon{HasImage: true, ImageVersion: 3}, want: Icon{HasImage: true, ImageVersion: 3}},
		{name: "unset", icon: Icon{}, want: Icon{}},
	}
	for _, tc := range tests {
		if tc.icon != tc.want {
			t.Errorf("%s: icon = %+v, want %+v", tc.name, tc.icon, tc.want)
		}
	}
}
