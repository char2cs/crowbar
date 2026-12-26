package cli_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func TestRecordsKeepsEveryFieldIncludingEmptyOnes(t *testing.T) {
	got := cli.Records("a\x00\x00b\x00", "\x00")

	if want := []string{"a", "", "b", ""}; !slices.Equal(got, want) {
		t.Fatalf("Records = %q, want %q", got, want)
	}
}
