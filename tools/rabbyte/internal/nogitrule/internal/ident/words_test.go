package ident_test

import (
	"fmt"
	"slices"
	"testing"
	"unicode"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule/internal/ident"
)

func capitalised(
	src string,
	path string,
) (names []string) {
	for _, word := range ident.Words([]byte(src), path) {
		if unicode.IsUpper(rune(word.Name[0])) {
			names = append(names, fmt.Sprintf("%s:%d", word.Name, word.Line))
		}
	}
	return names
}

func TestWords(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		want    []string
	}{
		{name: "rust lifetime does not open a char literal", file: "a.rs", content: "fn open<'a>(x: &'a str) {}\nstruct Branch;\n", want: []string{"Branch:2"}},
		{name: "ts block comment ends at the first terminator", file: "a.ts", content: "/* Branch /* Rebase */ Worktree */\n", want: []string{"Worktree:1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireWords(t, tt.file, tt.content, tt.want)
		})
	}
}

func requireWords(
	t *testing.T,
	file string,
	content string,
	want []string,
) {
	t.Helper()
	got := capitalised(content, file)
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
