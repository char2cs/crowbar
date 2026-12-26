package hunk_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

type topCase struct {
	name string
	text string
	want bool
}

func (tc topCase) run(t *testing.T) {
	if got := hunk.SingleFromTop(tc.text); got != tc.want {
		t.Fatalf("SingleFromTop = %v, want %v", got, tc.want)
	}
}

func TestSingleFromTop(t *testing.T) {
	cases := []topCase{
		{name: "counted ranges", text: "x\n@@ -1,4 +1,5 @@\n a\n", want: true},
		{name: "single lines", text: "x\n@@ -1 +1 @@\n a\n", want: true},
		{name: "starts further down", text: "x\n@@ -12,4 +12,5 @@\n a\n"},
		{name: "new side further down", text: "x\n@@ -1,4 +11,5 @@\n a\n"},
		{name: "old side further down", text: "x\n@@ -11,4 +1,5 @@\n a\n"},
		{name: "added file", text: "x\n@@ -0,0 +1,2 @@\n+a\n"},
		{name: "two hunks", text: "x\n@@ -1,4 +1,4 @@\n a\n@@ -20,4 +20,4 @@\n b\n"},
		{name: "no hunk", text: "x\nBinary files differ\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
