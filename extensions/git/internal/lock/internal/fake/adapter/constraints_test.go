package adapter_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type constraintsCase struct {
	name      string
	refuse    bool
	wantRules int
	wantErr   bool
}

func (tc constraintsCase) run(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	if tc.refuse {
		host.Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "no"), 1)
	}
	err := adapter.NewConstraints(host.Constraints).Set("f1", []rule.Rule{{Reason: "r", Then: "go"}})
	var refused veto.ConstraintRefusedError
	if errors.As(err, &refused) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	if got := len(host.Constraints.Rules(adapter.FolderTarget("f1"))); got != tc.wantRules {
		t.Fatalf("rules = %d, want %d", got, tc.wantRules)
	}
}

func TestConstraintsPushRulesAndTranslateRefusals(t *testing.T) {
	cases := []constraintsCase{
		{name: "pushed", wantRules: 1},
		{name: "refused", refuse: true, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
