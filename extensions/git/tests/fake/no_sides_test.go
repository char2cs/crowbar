package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

func TestNoSidesHasNeitherSide(t *testing.T) {
	texts, err := fake.NoSides{}.Opened()("a.go")

	present := texts.Old != nil || texts.New != nil
	if err != nil || present {
		t.Fatalf("got %+v %v", texts, err)
	}
}
