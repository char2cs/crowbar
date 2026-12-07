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
		Body("sentinel re-export", "var ErrX = wacogo.ErrX\n"),
		Body("re-export of a non-sentinel", "var ErrX = config.Default\n", At(1)),
		Body("non-sentinel name re-export", "var Default = config.ErrX\n", At(1)),
		Body("blank interface assertion", "var _ I = (*T)(nil)\n"),
		Body("grouped vars", "var (\n\tA = 1\n\tB = 2\n)\n", At(2), At(3)),
		Body("const is fine", "const A = 1\n"),
		Body("other call is flagged", "var ErrX = wrap(\"x\")\n", At(1)),
		Body("uninitialised var", "var x int\n", At(1)),
	})
}
