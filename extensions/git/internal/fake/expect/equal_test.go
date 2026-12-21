package expect_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
)

type recorder struct {
	failed  bool
	message string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(
	format string,
	args ...any,
) {
	r.failed = true
	r.message = fmt.Sprintf(format, args...)
}

func (r *recorder) TempDir() string {
	return ""
}

type equalReportsOnlyDifferingValuesCase struct {
	name       string
	got        []string
	want       []string
	wantFailed bool
}

func (tc equalReportsOnlyDifferingValuesCase) run(t *testing.T) {
	rec := &recorder{}
	expect.Equal(rec, tc.got, tc.want)
	if rec.failed != tc.wantFailed {
		t.Fatalf("failed = %v (%s)", rec.failed, rec.message)
	}
}

func TestEqualReportsOnlyDifferingValues(t *testing.T) {
	tests := []equalReportsOnlyDifferingValuesCase{
		{name: "same", got: []string{"a"}, want: []string{"a"}},
		{name: "different", got: []string{"a"}, want: []string{"b"}, wantFailed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type noErrorReportsAnErrorCase struct {
	name       string
	err        error
	wantFailed bool
}

func (tc noErrorReportsAnErrorCase) run(t *testing.T) {
	rec := &recorder{}
	expect.NoError(rec, tc.err)
	if rec.failed != tc.wantFailed {
		t.Fatalf("failed = %v (%s)", rec.failed, rec.message)
	}
}

func TestNoErrorReportsAnError(t *testing.T) {
	tests := []noErrorReportsAnErrorCase{
		{name: "none"},
		{name: "some", err: fmt.Errorf("boom"), wantFailed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
