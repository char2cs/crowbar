package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
)

func TestCheckRef(t *testing.T) {
	tests := []struct {
		name    string
		ref     string
		wantErr bool
	}{
		{name: "branch", ref: "main"},
		{name: "empty", ref: "", wantErr: true},
		{name: "option lookalike", ref: "--output=x", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := arg.CheckRef(tc.ref)
			if (err != nil) != tc.wantErr || (err != nil && !errors.As(err, new(arg.InvalidError))) {
				t.Fatalf("CheckRef(%q) = %v", tc.ref, err)
			}
		})
	}
}
