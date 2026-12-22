package budget

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

const (
	benchmarkDetail = "reported by %s"
	testDetail      = "whole run of %s, which asserts the budget"
)

var errNoNumber = errors.New("budget: the named test reported no number")

func benchmarkNumber() *regexp.Regexp {
	return regexp.MustCompile(`([0-9.]+) p95-us`)
}

func testNumber(
	name string,
) *regexp.Regexp {
	return regexp.MustCompile(`--- PASS: ` + regexp.QuoteMeta(name) + ` \(([0-9.]+)s\)`)
}

func declared(
	module string,
	row limit.Row,
) (
	found bool,
	err error,
) {
	files, err := filepath.Glob(filepath.Join(module, row.Package, "*_test.go"))
	if err != nil {
		return false, fmt.Errorf("find %s: %w", row.Test, err)
	}
	for _, file := range files {
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if parseErr != nil {
			return false, fmt.Errorf("find %s: %w", row.Test, parseErr)
		}
		if declaresFunc(parsed, row.Test) {
			return true, nil
		}
	}
	return false, nil
}

func declaresFunc(
	file *ast.File,
	name string,
) bool {
	for _, declaration := range file.Decls {
		function, isFunc := declaration.(*ast.FuncDecl)
		if !isFunc {
			continue
		}
		if function.Recv == nil && function.Name.Name == name {
			return true
		}
	}
	return false
}

func runExternal(
	ctx context.Context,
	module string,
	row limit.Row,
) limit.Verdict {
	args := []string{"test", "-count=1", "-tags", "noEmbed", "-v", "-run", "^" + row.Test + "$", row.Package}
	if row.Benchmark {
		args = []string{"test", "-count=1", "-tags", "noEmbed", "-run", "^$", "-bench", "^" + row.Test + "$", row.Package}
	}
	command := exec.CommandContext(ctx, "go")
	command.Args = append(command.Args, args...)
	command.Dir = module
	output, err := command.CombinedOutput()
	if err != nil {
		return limit.Verdict{Row: row, Failure: fmt.Errorf("%s: %w: %s", row.Test, err, output)}
	}
	return externalVerdict(row, output)
}

func externalVerdict(
	row limit.Row,
	output []byte,
) limit.Verdict {
	pattern, unit, detail := testNumber(row.Test), time.Second, testDetail
	if row.Benchmark {
		pattern, unit, detail = benchmarkNumber(), time.Microsecond, benchmarkDetail
	}
	match := pattern.FindSubmatch(output)
	if match == nil {
		return limit.Verdict{Row: row, Failure: fmt.Errorf("%s: %w", row.Test, errNoNumber)}
	}
	value, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil {
		return limit.Verdict{Row: row, Failure: fmt.Errorf("%s: %w", row.Test, err)}
	}
	return limit.Verdict{
		Row:      row,
		Observed: int64(value * float64(unit)),
		Count:    1,
		Detail:   fmt.Sprintf(detail, row.Test),
		Judged:   !row.Benchmark,
	}
}
