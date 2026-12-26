package scan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

type parseHunkShapeCase struct {
	name   string
	rest   string
	want   scan.HunkShape
	wantOK bool
}

func (tc parseHunkShapeCase) run(t *testing.T) {
	got, ok := scan.ParseHunkShape(tc.rest)
	if ok != tc.wantOK || got != tc.want {
		t.Fatalf("ParseHunkShape(%q) = %+v, %v", tc.rest, got, ok)
	}
}

func TestParseHunkShape(t *testing.T) {
	tests := []parseHunkShapeCase{
		{name: "both counts", rest: "-1,3 +4,5 @@ func", want: scan.HunkShape{OldStart: 1, OldLines: 3, NewStart: 4, NewLines: 5}, wantOK: true},
		{name: "implicit counts", rest: "-7 +8 @@", want: scan.HunkShape{OldStart: 7, OldLines: 1, NewStart: 8, NewLines: 1}, wantOK: true},
		{name: "no end marker", rest: "-1,3 +4,5"},
		{name: "one range", rest: "-1,3 @@"},
		{name: "wrong sign", rest: "+1,3 +4,5 @@"},
		{name: "bad start", rest: "-x,3 +4,5 @@"},
		{name: "bad count", rest: "-1,y +4,5 @@"},
		{name: "sign only", rest: "- +4 @@"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
