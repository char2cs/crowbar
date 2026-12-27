package output_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

func TestTextRefusesMoreThanItsLimitInsteadOfLosingTheRest(t *testing.T) {
	text := output.NewText(4)
	if _, err := text.Write([]byte("abcd")); err != nil {
		t.Fatal(err)
	}

	_, err := text.Write([]byte("e"))

	if !errors.Is(err, output.ErrTooLarge) || text.String() != "abcd" {
		t.Fatalf("err = %v, text %q", err, text.String())
	}
}
