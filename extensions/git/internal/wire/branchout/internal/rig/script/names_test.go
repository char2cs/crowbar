package script

import "testing"

func TestNamesReturnsTheConfiguredName(t *testing.T) {
	names := Names{Name: "abcd1234"}
	if got := names.Short(); got != "abcd1234" {
		t.Fatalf("Short = %q", got)
	}
}
