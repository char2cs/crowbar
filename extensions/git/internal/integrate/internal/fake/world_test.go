package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type worldCase struct {
	name string
	act  func(w *fake.World)
	read func(w *fake.World) []string
	want []string
}

func (tc worldCase) run(t *testing.T) {
	w := fake.NewWorld()
	tc.act(w)
	got := tc.read(w)
	if len(got) != len(tc.want) {
		t.Fatalf("got %v, want %v", got, tc.want)
	}
	for i := range got {
		if got[i] != tc.want[i] {
			t.Fatalf("got %v, want %v", got, tc.want)
		}
	}
}

func TestWorldRecordsWhatItWasAskedToDo(t *testing.T) {
	cases := []worldCase{
		{
			name: "warnings",
			act:  func(w *fake.World) { w.Warn("careful") },
			read: func(w *fake.World) []string { return w.Warns() },
			want: []string{"careful"},
		},
		{
			name: "states",
			act:  func(w *fake.World) { _ = w.SetState("space", "f1", kind.State{Phase: kind.PhaseBusy}) },
			read: func(w *fake.World) []string { return w.States() },
			want: []string{"f1=busy:"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorldServiceIsWiredOverItsDeps(t *testing.T) {
	w := fake.NewWorld()
	w.SetOutcome(plan.Outcome{})
	if w.Service() == nil || w.Deps().Folders == nil {
		t.Fatal("service not wired")
	}
}
