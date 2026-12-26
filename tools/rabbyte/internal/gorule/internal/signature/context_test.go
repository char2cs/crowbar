package signature_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
)

func TestContext(t *testing.T) {
	ruletest.RunFileCases(t, signature.Context, []ruletest.Case{
		ruletest.Body("context first is fine", "func f(ctx context.Context, a int) {}\n"),
		ruletest.Body("context second", "func f(a int, ctx context.Context) {}\n", ruletest.At(1)),
		ruletest.Body("stored in struct", "type T struct {\n\tctx context.Context\n}\n", ruletest.At(2)),
		ruletest.Body("func literal", "var _ = func(a int, ctx context.Context) {}\n", ruletest.At(1)),
		ruletest.Body("context only is fine", "func f(ctx context.Context) {}\n"),
		ruletest.Body("other selector is fine", "type T struct {\n\tw io.Writer\n}\n"),
	})
}
