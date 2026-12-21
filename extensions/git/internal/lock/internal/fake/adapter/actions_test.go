package adapter_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
)

type actionsCase struct {
	name  string
	items []action.State
}

func (tc actionsCase) run(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	actions := adapter.NewActions(host.Decorations)
	if err := actions.Set("f1", tc.items); err != nil {
		t.Fatal(err)
	}
	if got := actions.Get("f1"); !reflect.DeepEqual(got, tc.items) {
		t.Fatalf("Get = %+v, want %+v", got, tc.items)
	}
}

func TestActionsRoundTripTheStatesOnTheActionsSurface(t *testing.T) {
	cases := []actionsCase{
		{name: "none"},
		{name: "two states", items: []action.State{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
