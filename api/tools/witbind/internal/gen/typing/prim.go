package typing

type Prim struct {
	Go    string
	Host  string
	Width int
	Lift  string
	Lower string
}

const (
	Width8     = 1
	Width16    = 2
	Width32    = 4
	genWidth64 = 8
)

func PrimOf(name string) (
	prim Prim,
	found bool,
) {
	return genPrimOf(name, AbiPackage+".")
}

func PrimOfLocal(name string) (
	prim Prim,
	found bool,
) {
	return genPrimOf(name, "")
}

func genPrimOf(
	name string,
	qualifier string,
) (
	prim Prim,
	found bool,
) {
	switch name {
	case "bool":
		return Prim{"bool", "host.Bool", Width8, "uint32(%s) != 0", qualifier + "BoolBits(%s)"}, true
	case "u8":
		return Prim{"uint8", "host.U8", Width8, "uint8(%s)", "uint64(%s)"}, true
	case "u16":
		return Prim{"uint16", "host.U16", Width16, "uint16(%s)", "uint64(%s)"}, true
	case "u32":
		return Prim{"uint32", "host.U32", Width32, "uint32(%s)", "uint64(%s)"}, true
	case "u64":
		return Prim{"uint64", "host.U64", genWidth64, "%s", "%s"}, true
	case "s8":
		return Prim{"int8", "host.S8", Width8, "int8(%s)", "uint64(uint32(int32(%s)))"}, true
	case "s16":
		return Prim{"int16", "host.S16", Width16, "int16(%s)", "uint64(uint32(int32(%s)))"}, true
	case "s32":
		return Prim{"int32", "host.S32", Width32, "int32(%s)", "uint64(uint32(%s))"}, true
	case "s64":
		return Prim{"int64", "host.S64", genWidth64, "int64(%s)", "uint64(%s)"}, true
	case "f32":
		return Prim{"float32", "host.F32", Width32, "math.Float32frombits(uint32(%s))", "uint64(math.Float32bits(%s))"}, true
	case "f64":
		return Prim{"float64", "host.F64", genWidth64, "math.Float64frombits(%s)", "math.Float64bits(%s)"}, true
	case "char":
		return Prim{"rune", "host.Char", Width32, "rune(uint32(%s))", "uint64(uint32(%s))"}, true
	}
	return Prim{}, false
}
