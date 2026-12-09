package search_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/search"
)

func TestInvalidErrorNamesTheReason(t *testing.T) {
	if got := (search.InvalidError{Reason: "ref is required"}).Error(); got != "search: ref is required" {
		t.Fatalf("error = %q", got)
	}
}
