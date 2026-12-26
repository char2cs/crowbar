package script_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func assertLines(
	t *testing.T,
	got []int,
	want []int,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestExpression(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []int
	}{
		{name: "comment inside braces", src: "a /* x */ }", want: []int{1}},
		{name: "stops at the closing brace", src: "a } // outside\n"},
		{name: "nested braces stay inside", src: "{ b } // inside\n}\n", want: []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, script.Expression(cursor.New([]byte(tt.src))), tt.want)
		})
	}
}
