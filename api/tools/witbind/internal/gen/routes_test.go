package gen

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type routesCase struct {
	name  string
	owner *model.Interface
	split bool
	lift  string
	lower string
}

func (tc routesCase) check(t *testing.T) {
	router := routes{split: map[*model.Interface]bool{tc.owner: tc.split}}
	if router.Lift(tc.owner) != tc.lift || router.Lower(tc.owner) != tc.lower {
		t.Fatalf("lift = %s, lower = %s", router.Lift(tc.owner), router.Lower(tc.owner))
	}
}

func TestRoutesNameTheCodecPackage(t *testing.T) {
	cases := []routesCase{
		{name: "whole interface", owner: &model.Interface{Name: "whole-one"}, lift: "wholeone", lower: "wholeone"},
		{name: "split interface", owner: &model.Interface{Name: "large"}, split: true, lift: "lift", lower: "lower"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
