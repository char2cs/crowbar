package dockerfile_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/dockerfile"
)

func TestDockerfile(t *testing.T) {
	scantest.Run(t, dockerfile.Scan, []scantest.Case{
		{Name: "comment line", Src: "FROM a\n# x\nRUN b\n", Want: []int{2}},
		{Name: "indented comment", Src: "RUN a \\\n  # x\n  && b\n", Want: []int{2}},
		{Name: "parser directive is a comment", Src: "# syntax=docker/dockerfile:1\nFROM a\n", Want: []int{1}},
		{Name: "inline hash is not a comment", Src: "RUN echo a # b\n"},
		{Name: "no comments", Src: "FROM a\nRUN b\n"},
		{Name: "empty", Src: ""},
	})
}
