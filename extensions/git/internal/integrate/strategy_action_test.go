package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type strategyActionCase struct {
	name   string
	values string
	fault  bool
	kind   guest.ErrorKind
	stored []string
}

func (tc strategyActionCase) run(t *testing.T) {
	w := newWorld()
	if tc.fault {
		w.faults["set-strategy"] = errBoom
	}
	result, err := invoke(t, w, "git.set-merge-strategy", guest.Call{FolderKey: aKey}, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if tc.fault {
		requireKind(t, err, guest.KindFailed)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(tc.stored, w.stored) {
		t.Fatalf("stored = %v, want %v", w.stored, tc.stored)
	}
}

func TestStrategyAction(t *testing.T) {
	cases := []strategyActionCase{
		{name: "stores the strategy for the folder", values: `{"workspace":"f1","strategy":"squash"}`, stored: []string{"wt:a=squash"}},
		{name: "a failed store", values: `{"strategy":"squash"}`, fault: true},
		{name: "malformed values", values: `x`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
