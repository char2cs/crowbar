package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestRetryDispatchesOnTheKindOfTheRetryState(t *testing.T) {
	var ran []string
	route := func(name string) guest.ActionFunc {
		return func(
			guest.Call,
			string,
		) (guest.ActionResult, error) {
			ran = append(ran, name)
			return guest.ActionResult{Value: name}, nil
		}
	}
	retry := app.NewRetryRoutes(route("provision"), route("integrate"), route("discard"))
	cases := []struct {
		name     string
		state    string
		want     string
		wantKind guest.ErrorKind
	}{
		{"provision state", `{"kind":"provision","branch":"b"}`, "provision", ""},
		{"integrate state", `{"kind":"integrate","folders":["a"]}`, "integrate", ""},
		{"discard state", `{"kind":"discard","checked":true}`, "discard", ""},
		{"unknown kind", `{"kind":"other"}`, "", guest.KindInvalid},
		{"state without a kind", `{"checked":true}`, "", guest.KindInvalid},
		{"unreadable state", "{", "", guest.KindInvalid},
		{"no state", "", "", guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran = nil
			result, err := retry.Retry(guest.Call{RetryState: tc.state}, "")
			if tc.wantKind != "" {
				if guest.AsError(err).Kind != tc.wantKind || len(ran) != 0 {
					t.Fatalf("err = %v, ran = %v", err, ran)
				}
				return
			}
			if err != nil || result.Value != tc.want || len(ran) != 1 {
				t.Fatalf("result = %+v, err = %v, ran = %v", result, err, ran)
			}
		})
	}
}
