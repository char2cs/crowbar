package rig

import "testing"

func TestFixedNamesReturnsTheConfiguredName(t *testing.T) {
	RequireEqual(t, fixedNames{short: "abcd1234"}.Short(), "abcd1234")
}
