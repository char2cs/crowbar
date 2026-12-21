package fake_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

type recorder struct {
	failed bool
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(
	format string,
	args ...any,
) {
	r.failed = true
	_ = fmt.Sprintf(format, args...)
}

type kindCase struct {
	name       string
	err        error
	want       problem.ErrorKind
	wantFailed bool
}

func (tc kindCase) run(t *testing.T) {
	r := &recorder{}
	fake.RequireKind(r, tc.err, tc.want)
	if r.failed != tc.wantFailed {
		t.Fatalf("failed = %v", r.failed)
	}
}

func TestRequireKindFailsOnAMismatch(t *testing.T) {
	cases := []kindCase{
		{name: "match", err: problem.Invalid("x"), want: problem.KindInvalid},
		{name: "nil error", want: problem.KindInvalid, wantFailed: true},
		{name: "other kind", err: problem.Invalid("x"), want: problem.KindNotFound, wantFailed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSavedQuotesTheKeys(t *testing.T) {
	if got := fake.Saved("a", "b"); got != `{"kind":"integrate","folders":["a","b"]}` {
		t.Fatalf("saved = %s", got)
	}
}

func TestRefusedWithAndIsBusyClassifyErrors(t *testing.T) {
	if !fake.RefusedWith(refuse.Error{Reason: "why"}, "why") || fake.RefusedWith(problem.Invalid("x"), "why") {
		t.Fatal("RefusedWith misclassified")
	}
	if !fake.IsBusy(refuse.BusyError{}) || fake.IsBusy(problem.Invalid("x")) {
		t.Fatal("IsBusy misclassified")
	}
}

func TestRequireFinishedChecksTheNote(t *testing.T) {
	w := fake.NewWorld()
	if _, err := w.Start("integrate", "Integrating", "f1"); err != nil {
		t.Fatal(err)
	}
	_ = w.Operation().Succeed("done")
	r := &recorder{}
	fake.RequireFinished(r, w, "done")
	if r.failed {
		t.Fatal("matching note reported as failure")
	}
	fake.RequireFinished(r, w, "other")
	if !r.failed {
		t.Fatal("note mismatch not reported")
	}
}
