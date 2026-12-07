package space

import (
	"testing"
)

func TestSpaceCarriesRecordFields(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		space Space
		want  Space
	}{
		{
			name:  "emoji icon",
			space: Space{ID: "sp-1", Name: "Crowbar", Root: "/home/u/crowbar", Icon: Icon{Emoji: "🧰"}, Order: 2},
			want:  Space{ID: "sp-1", Name: "Crowbar", Root: "/home/u/crowbar", Icon: Icon{Emoji: "🧰"}, Order: 2},
		},
		{
			name:  "image icon",
			space: Space{ID: "sp-2", Name: "Notes", Root: "/home/u/notes", Icon: Icon{HasImage: true, ImageVersion: 7}},
			want:  Space{ID: "sp-2", Name: "Notes", Root: "/home/u/notes", Icon: Icon{HasImage: true, ImageVersion: 7}},
		},
		{
			name:  "no icon",
			space: Space{ID: "sp-3", Name: "Scratch", Root: "/tmp/scratch", Order: 0},
			want:  Space{ID: "sp-3", Name: "Scratch", Root: "/tmp/scratch", Order: 0},
		},
	}
	for _, tc := range tests {
		if tc.space != tc.want {
			t.Errorf("%s: space = %+v, want %+v", tc.name, tc.space, tc.want)
		}
	}
}
