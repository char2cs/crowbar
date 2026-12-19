package session_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type retryCase struct {
	name     string
	state    string
	want     string
	wantKind problem.ErrorKind
}

func (tc retryCase) run(t *testing.T) {
	var ran []string
	retry := session.NewRetryRoutes(recording("provision", &ran), recording("integrate", &ran), recording("discard", &ran))
	result, err := retry(invocation.Call{RetryState: tc.state}, "")
	if tc.wantKind != "" {
		if problem.AsError(err).Kind != tc.wantKind || len(ran) > 0 {
			t.Fatalf("err = %v, ran = %v", err, ran)
		}
		return
	}
	served := slices.Equal(ran, []string{tc.want}) && result.Value == tc.want
	if err != nil || !served {
		t.Fatalf("result = %+v, err = %v, ran = %v", result, err, ran)
	}
}

func recording(
	name string,
	ran *[]string,
) route.ActionFunc {
	return func(
		invocation.Call,
		string,
	) (
		answer.ActionResult,
		error,
	) {
		*ran = append(*ran, name)
		return answer.ActionResult{Value: name}, nil
	}
}

func TestRetryDispatchesOnTheKindOfTheRetryState(t *testing.T) {
	cases := []retryCase{
		{name: "provision state", state: `{"kind":"provision","branch":"b"}`, want: "provision"},
		{name: "integrate state", state: `{"kind":"integrate","folders":["a"]}`, want: "integrate"},
		{name: "discard state", state: `{"kind":"discard","checked":true}`, want: "discard"},
		{name: "unknown kind", state: `{"kind":"other"}`, wantKind: problem.KindInvalid},
		{name: "state without a kind", state: `{"checked":true}`, wantKind: problem.KindInvalid},
		{name: "unreadable state", state: "{", wantKind: problem.KindInvalid},
		{name: "no state", wantKind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
