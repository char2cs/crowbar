package typing_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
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

func TestShared(t *testing.T) {
	for _, name := range []string{"bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string"} {
		if !typing.Shared(typing.Exported(name)) {
			t.Fatalf("Shared(%s) = false", typing.Exported(name))
		}
	}
	for _, key := range []string{"", "Unit", "IRec", "OptBool"} {
		if typing.Shared(key) {
			t.Fatalf("Shared(%s) = true", key)
		}
	}
}
