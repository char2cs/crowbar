package app_test

import "testing"

func TestNew_WiresEveryUsecase(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Usecases), "Usecases")
}
