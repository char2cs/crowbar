package state_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/state"
)

func TestPackageVar(t *testing.T) {
	ruletest.RunFileCases(t, state.PackageVar, []ruletest.Case{
		ruletest.Body("mutable var", "var x = 1\n", ruletest.At(1)),
		ruletest.Body("errors.New sentinel", "var ErrX = errors.New(\"x\")\n"),
		ruletest.Body("fmt.Errorf sentinel", "var ErrX = fmt.Errorf(\"x\")\n"),
		ruletest.Body("problem.New sentinel", "var ErrX = problem.New(CodeX, \"x\")\n"),
		{Name: "unqualified New in package problem", Files: map[string]string{"a.go": "package problem\n\nvar ErrX = New(CodeX, \"x\")\n"}},
		{Name: "unqualified New elsewhere", Files: map[string]string{"a.go": "package p\n\nvar ErrX = New(CodeX, \"x\")\n"}, Want: []string{"a.go:3"}},
		{Name: "other unqualified call in package problem", Files: map[string]string{"a.go": "package problem\n\nvar ErrX = wrap(\"x\")\n"}, Want: []string{"a.go:3"}},
		ruletest.Body("sentinel re-export", "var ErrX = wacogo.ErrX\n"),
		ruletest.Body("re-export of a non-sentinel", "var ErrX = config.Default\n", ruletest.At(1)),
		ruletest.Body("non-sentinel name re-export", "var Default = config.ErrX\n", ruletest.At(1)),
		ruletest.Body("go:embed var", "//go:embed vocabulary.yaml\nvar vocabulary []byte\n"),
		ruletest.Body("go:embed in a group", "var (\n\t//go:embed a.yaml\n\ta []byte\n\tb = 1\n)\n", ruletest.At(4)),
		ruletest.Body("go:embed with a value is flagged", "//go:embed a.yaml\nvar a = []byte(nil)\n", ruletest.At(2)),
		ruletest.Body("blank interface assertion", "var _ I = (*T)(nil)\n"),
		ruletest.Body("grouped vars", "var (\n\tA = 1\n\tB = 2\n)\n", ruletest.At(2), ruletest.At(3)),
		ruletest.Body("const is fine", "const A = 1\n"),
		ruletest.Body("other call is flagged", "var ErrX = wrap(\"x\")\n", ruletest.At(1)),
		ruletest.Body("uninitialised var", "var x int\n", ruletest.At(1)),
	})
}
