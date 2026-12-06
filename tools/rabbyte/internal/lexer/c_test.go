package lexer_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer"
)

func TestC(t *testing.T) {
	Run(t, lexer.C, []Case{
		{Name: "line comment", Src: "int a;\n// x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "int a; // x\n", Want: []int{1}},
		{Name: "block comment", Src: "/* x\ny */\nint a;\n", Want: []int{1}},
		{Name: "url in string", Src: "char *a = \"https://x.test\";\n"},
		{Name: "escaped quote in string", Src: "char *a = \"\\\" // no\";\n"},
		{Name: "character literal", Src: "char a = '\"'; // yes\n", Want: []int{1}},
		{Name: "objective c string", Src: "NSString *a = @\"//no\";\n"},
		{Name: "no comments", Src: "int a;\n"},
	})
}
