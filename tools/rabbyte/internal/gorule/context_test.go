package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestContext(t *testing.T) {
	RunFileCases(t, gorule.Context, []Case{
		Body("context first is fine", "func f(ctx context.Context, a int) {}\n"),
		Body("context second", "func f(a int, ctx context.Context) {}\n", At(1)),
		Body("stored in struct", "type T struct {\n\tctx context.Context\n}\n", At(2)),
		Body("func literal", "var _ = func(a int, ctx context.Context) {}\n", At(1)),
		Body("context only is fine", "func f(ctx context.Context) {}\n"),
		Body("other selector is fine", "type T struct {\n\tw io.Writer\n}\n"),
	})
}
