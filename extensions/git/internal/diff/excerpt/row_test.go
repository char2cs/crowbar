package excerpt_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
)

func TestEachKindOfRowCountsOnItsOwnSide(t *testing.T) {
	text := fileHeader + "@@ -7,3 +9,3 @@\n a\n-b\n\\ No newline at end of file\n+B\n\n d\n e\n"
	cases := []excerptCase{
		{
			name: "a new line after an old line without its end", text: text, place: excerpt.Place{Side: "new", Start: 10, Line: 10},
			want: fileHeader + "@@ -7,2 +9,2 @@\n a\n-b\n\\ No newline at end of file\n+B\n",
		},
		{
			name: "a line git prints as nothing is on both sides", text: text, place: excerpt.Place{Side: "old", Start: 9, Line: 9},
			want: fileHeader + "@@ -8,2 +10,2 @@\n-b\n\\ No newline at end of file\n+B\n\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
