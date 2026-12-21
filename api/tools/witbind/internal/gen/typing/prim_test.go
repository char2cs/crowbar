package typing

import "testing"

type genPrimCase struct {
	name  string
	wit   string
	goTyp string
	host  string
	width int
	found bool
}

func (tc genPrimCase) check(t *testing.T) {
	prim, found := PrimOf(tc.wit)
	if found != tc.found {
		t.Fatalf("found = %v, want %v", found, tc.found)
	}
	have := [3]any{prim.Go, prim.Host, prim.Width}
	if have != [3]any{tc.goTyp, tc.host, tc.width} {
		t.Fatalf("prim = %+v", prim)
	}
}

func TestPrimOf(t *testing.T) {
	cases := []genPrimCase{
		{name: "bool", wit: "bool", goTyp: "bool", host: "host.Bool", width: 1, found: true},
		{name: "u8", wit: "u8", goTyp: "uint8", host: "host.U8", width: 1, found: true},
		{name: "u16", wit: "u16", goTyp: "uint16", host: "host.U16", width: 2, found: true},
		{name: "u32", wit: "u32", goTyp: "uint32", host: "host.U32", width: 4, found: true},
		{name: "u64", wit: "u64", goTyp: "uint64", host: "host.U64", width: 8, found: true},
		{name: "s8", wit: "s8", goTyp: "int8", host: "host.S8", width: 1, found: true},
		{name: "s16", wit: "s16", goTyp: "int16", host: "host.S16", width: 2, found: true},
		{name: "s32", wit: "s32", goTyp: "int32", host: "host.S32", width: 4, found: true},
		{name: "s64", wit: "s64", goTyp: "int64", host: "host.S64", width: 8, found: true},
		{name: "f32", wit: "f32", goTyp: "float32", host: "host.F32", width: 4, found: true},
		{name: "f64", wit: "f64", goTyp: "float64", host: "host.F64", width: 8, found: true},
		{name: "char", wit: "char", goTyp: "rune", host: "host.Char", width: 4, found: true},
		{name: "string is not scalar", wit: "string", found: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestPrimOfLocalDropsQualifier(t *testing.T) {
	qualified, _ := PrimOf("bool")
	local, found := PrimOfLocal("bool")
	qualifiedOnlyInAbi := qualified.Lower == "abi.BoolBits(%s)" && local.Lower == "BoolBits(%s)"
	if !found || !qualifiedOnlyInAbi {
		t.Fatalf("qualified = %q, local = %q", qualified.Lower, local.Lower)
	}
}
