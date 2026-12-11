package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestPackageVar(t *testing.T) {
	RunFileCases(t, gorule.PackageVar, []Case{
		Body("mutable var", "var x = 1\n", At(1)),
		Body("errors.New sentinel", "var ErrX = errors.New(\"x\")\n"),
		Body("fmt.Errorf sentinel", "var ErrX = fmt.Errorf(\"x\")\n"),
		Body("problem.New sentinel", "var ErrX = problem.New(CodeX, \"x\")\n"),
		{Name: "unqualified New in package problem", Files: map[string]string{"a.go": "package problem\n\nvar ErrX = New(CodeX, \"x\")\n"}},
		{Name: "unqualified New elsewhere", Files: map[string]string{"a.go": "package p\n\nvar ErrX = New(CodeX, \"x\")\n"}, Want: []string{"a.go:3"}},
		{Name: "other unqualified call in package problem", Files: map[string]string{"a.go": "package problem\n\nvar ErrX = wrap(\"x\")\n"}, Want: []string{"a.go:3"}},
		Body("sentinel re-export", "var ErrX = wacogo.ErrX\n"),
		Body("re-export of a non-sentinel", "var ErrX = config.Default\n", At(1)),
		Body("non-sentinel name re-export", "var Default = config.ErrX\n", At(1)),
		Body("go:embed var", "//go:embed vocabulary.yaml\nvar vocabulary []byte\n"),
		Body("go:embed in a group", "var (\n\t//go:embed a.yaml\n\ta []byte\n\tb = 1\n)\n", At(4)),
		Body("go:embed with a value is flagged", "//go:embed a.yaml\nvar a = []byte(nil)\n", At(2)),
		Body("blank interface assertion", "var _ I = (*T)(nil)\n"),
		Body("grouped vars", "var (\n\tA = 1\n\tB = 2\n)\n", At(2), At(3)),
		Body("const is fine", "const A = 1\n"),
		Body("other call is flagged", "var ErrX = wrap(\"x\")\n", At(1)),
		Body("uninitialised var", "var x int\n", At(1)),
	})
}
