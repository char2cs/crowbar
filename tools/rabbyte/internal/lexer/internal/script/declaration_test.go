package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func TestDeclaration(t *testing.T) {
	scantest.Run(t, script.Declaration, []scantest.Case{
		{Name: "reference at the top is allowed", Src: "/// <reference types=\"vite/client\" />\n\ndeclare const a: string\n"},
		{Name: "several references at the top are allowed", Src: "/// <reference types=\"a\" />\n/// <reference path=\"b.d.ts\" />\ndeclare const a: string\n"},
		{Name: "reference after code is flagged", Src: "declare const a: string\n/// <reference types=\"a\" />\n", Want: []int{2}},
		{Name: "reference after a comment is flagged", Src: "// x\n/// <reference types=\"a\" />\n", Want: []int{1, 2}},
		{Name: "other comment is flagged", Src: "/// <reference types=\"a\" />\n// x\n", Want: []int{2}},
		{Name: "plain triple slash is flagged", Src: "/// x\n", Want: []int{1}},
		{Name: "no comments", Src: "declare const a: string\n"},
	})
}
