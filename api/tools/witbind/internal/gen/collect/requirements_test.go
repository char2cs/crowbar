package collect

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func TestRequirementsDrainInOrder(t *testing.T) {
	var queue Requirements
	if _, found := queue.Next(); found {
		t.Fatal("an empty queue has no requirement")
	}
	first := &model.Type{Name: "first"}
	second := &model.Type{Name: "second"}
	queue.add(first, Lift)
	queue.add(second, Lower)
	cases := []Requirement{{Type: first, Dir: Lift}, {Type: second, Dir: Lower}}
	for _, want := range cases {
		got, found := queue.Next()
		if !found || got != want {
			t.Fatalf("requirement = %+v, found %v, want %+v", got, found, want)
		}
	}
	if _, found := queue.Next(); found {
		t.Fatal("a drained queue has no requirement")
	}
}
