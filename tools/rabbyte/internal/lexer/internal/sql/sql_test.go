package sql_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/scantest"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/sql"
)

func TestSQL(t *testing.T) {
	scantest.Run(t, sql.Scan, []scantest.Case{
		{Name: "line comment", Src: "select 1;\n-- x\n", Want: []int{2}},
		{Name: "trailing comment", Src: "select 1; -- x\n", Want: []int{1}},
		{Name: "block comment", Src: "/* a\nb */\nselect 1;\n", Want: []int{1}},
		{Name: "dashes in string", Src: "select '-- no';\n"},
		{Name: "doubled quote in string", Src: "select 'it''s -- no';\n"},
		{Name: "dashes in identifier", Src: "select \"a -- no\" from t;\n"},
		{Name: "dashes in backticks", Src: "select `a -- no` from t;\n"},
		{Name: "block marker in string", Src: "select '/* no */';\n"},
		{Name: "dollar quoted body", Src: "do $$ select 1; -- no\n$$;\n-- yes\n", Want: []int{3}},
		{Name: "minus is not a comment", Src: "select 1 - 1;\n"},
		{Name: "no comments", Src: "select 1;\n"},
	})
}
