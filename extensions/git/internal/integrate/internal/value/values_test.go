package value_test

import (
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

type decodeValuesCase struct {
	name   string
	raw    string
	want   value.StrategyValues
	failed bool
}

func (tc decodeValuesCase) run(t *testing.T) {
	got, err := value.DecodeValues[value.StrategyValues](tc.raw)
	if (err != nil) != tc.failed || got != tc.want {
		t.Fatalf("DecodeValues(%q) = %+v, %v", tc.raw, got, err)
	}
}

func TestDecodeValues(t *testing.T) {
	cases := []decodeValuesCase{
		{name: "empty input", raw: ""},
		{name: "bad json", raw: "{", failed: true},
		{name: "valid json", raw: `{"strategy":"rebase"}`, want: value.StrategyValues{Strategy: scope.StrategyRebase}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type encodeValueCase struct {
	name   string
	value  any
	want   string
	failed bool
}

func (tc encodeValueCase) run(t *testing.T) {
	got, err := value.EncodeValue(tc.value)
	if (err != nil) != tc.failed || got != tc.want {
		t.Fatalf("EncodeValue = %q, %v, want %q", got, err, tc.want)
	}
}

func TestEncodeValue(t *testing.T) {
	cases := []encodeValueCase{
		{name: "a struct", value: value.StrategyValues{Strategy: scope.StrategySquash}, want: `{"strategy":"squash"}`},
		{name: "a value json cannot hold", value: make(chan int), failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
