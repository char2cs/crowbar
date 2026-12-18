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

func TestEqualReportsOnlyDifferingValues(t *testing.T) {
	tests := []struct {
		name       string
		got        []string
		want       []string
		wantFailed bool
	}{
		{name: "same", got: []string{"a"}, want: []string{"a"}},
		{name: "different", got: []string{"a"}, want: []string{"b"}, wantFailed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recorder{}
			expect.Equal(rec, tc.got, tc.want)
			if rec.failed != tc.wantFailed {
				t.Fatalf("failed = %v (%s)", rec.failed, rec.message)
			}
		})
	}
}

func TestNoErrorReportsAnError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantFailed bool
	}{
		{name: "none"},
		{name: "some", err: fmt.Errorf("boom"), wantFailed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recorder{}
			expect.NoError(rec, tc.err)
			if rec.failed != tc.wantFailed {
				t.Fatalf("failed = %v (%s)", rec.failed, rec.message)
			}
		})
	}
}
