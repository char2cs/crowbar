package typing_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
)

func TestCall(t *testing.T) {
	tests := []struct {
		name string
		op   string
		key  string
		want string
	}{
		{name: "primitive", op: typing.OpLiftFlat, key: "U8", want: "abi.LiftFlatU8"},
		{name: "string", op: typing.OpStoreMem, key: "String", want: "abi.StoreMemString"},
		{name: "record", op: typing.OpLoadMem, key: "IRec", want: "LoadMemIRec"},
		{name: "option", op: typing.OpLowerFlat, key: "OptBool", want: "LowerFlatOptBool"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := typing.Call(tc.op, tc.key); got != tc.want {
				t.Fatalf("Call = %s, want %s", got, tc.want)
			}
		})
	}
}
