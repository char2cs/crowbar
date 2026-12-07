package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

func TestIgnorePatternSemantics(t *testing.T) {
	const repo = "/repo"
	cases := []struct {
		name  string
		lines []string
		path  string
		isDir bool
		want  bool
	}{
		{"directory slash on dir", []string{"node_modules/"}, "/repo/node_modules", true, true},
		{"directory slash on file", []string{"node_modules/"}, "/repo/node_modules", false, false},
		{"directory slash covers children", []string{"vendor/"}, "/repo/vendor/lib.go", false, true},
		{"unanchored at root", []string{"build"}, "/repo/build", true, true},
		{"unanchored at depth", []string{"build"}, "/repo/src/build", true, true},
		{"unanchored sibling not matched", []string{"build"}, "/repo/src", true, false},
		{"anchored at root", []string{"/build"}, "/repo/build", true, true},
		{"anchored not at depth", []string{"/build"}, "/repo/src/build", true, false},
		{"anchored covers children", []string{"/build"}, "/repo/build/out.o", false, true},
		{"anchored not matching similar name", []string{"/build"}, "/repo/src/build.go", false, false},
		{"negation reincludes", []string{"build", "!build"}, "/repo/build", true, false},
		{"negation order matters", []string{"!build", "build"}, "/repo/build", true, true},
		{"wildcard negation", []string{"*.log", "!important.log"}, "/repo/important.log", false, false},
		{"wildcard match", []string{"*.log", "!important.log"}, "/repo/debug.log", false, true},
		{"wildcard suffix at depth", []string{"*.go"}, "/repo/sub/main.go", false, true},
		{"comment line", []string{"# note", "*.log"}, "/repo/note", false, false},
		{"comment then pattern", []string{"# note", "*.log"}, "/repo/app.log", false, true},
		{"blank and spaces", []string{"", "   ", "*.log"}, "/repo/app.log", false, true},
		{"blank and spaces keep others", []string{"", "   ", "*.log"}, "/repo/app.go", false, false},
		{"escaped bang", []string{`\!important.log`}, "/repo/!important.log", false, true},
		{"escaped hash", []string{`\#file`}, "/repo/#file", false, true},
		{"double star", []string{"a/**/gen"}, "/repo/a/b/c/gen", false, true},
		{"double star elsewhere", []string{"a/**/gen"}, "/repo/b/gen", false, false},
		{"invalid glob skipped", []string{"[", "*.log"}, "/repo/app.log", false, true},
		{"lone slash skipped", []string{"/"}, "/repo/src", true, false},
		{"base itself is never matched", []string{"repo"}, "/repo", true, false},
		{"path outside base", []string{"*.log"}, "/elsewhere/app.log", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := tree.NewIgnoreMatcher([]tree.IgnoreSource{{Base: repo, Lines: tc.lines}})

			assert.Equal(t, tc.want, probe{path: tc.path, isDir: tc.isDir}.against(m))
		})
	}
}
