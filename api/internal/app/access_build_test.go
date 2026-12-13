package app_test

import "testing"

func TestNew_WiresEveryAccess(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Access), "Access")
}
