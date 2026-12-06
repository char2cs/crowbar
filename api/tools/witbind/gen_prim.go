package witbind

type genPrim struct {
	Go    string
	Host  string
	Width int
	Lift  string
	Lower string
}

const (
	genWidth8  = 1
	genWidth16 = 2
	genWidth32 = 4
	genWidth64 = 8
)

func genPrimOf(name string) (
	prim genPrim,
	found bool,
) {
	switch name {
	case "bool":
		return genPrim{"bool", "host.Bool", genWidth8, "uint32(%s) != 0", "boolBits(%s)"}, true
	case "u8":
		return genPrim{"uint8", "host.U8", genWidth8, "uint8(%s)", "uint64(%s)"}, true
	case "u16":
		return genPrim{"uint16", "host.U16", genWidth16, "uint16(%s)", "uint64(%s)"}, true
	case "u32":
		return genPrim{"uint32", "host.U32", genWidth32, "uint32(%s)", "uint64(%s)"}, true
	case "u64":
		return genPrim{"uint64", "host.U64", genWidth64, "%s", "%s"}, true
	case "s8":
		return genPrim{"int8", "host.S8", genWidth8, "int8(%s)", "uint64(uint32(int32(%s)))"}, true
	case "s16":
		return genPrim{"int16", "host.S16", genWidth16, "int16(%s)", "uint64(uint32(int32(%s)))"}, true
	case "s32":
		return genPrim{"int32", "host.S32", genWidth32, "int32(%s)", "uint64(uint32(%s))"}, true
	case "s64":
		return genPrim{"int64", "host.S64", genWidth64, "int64(%s)", "uint64(%s)"}, true
	case "f32":
		return genPrim{"float32", "host.F32", genWidth32, "math.Float32frombits(uint32(%s))", "uint64(math.Float32bits(%s))"}, true
	case "f64":
		return genPrim{"float64", "host.F64", genWidth64, "math.Float64frombits(%s)", "math.Float64bits(%s)"}, true
	case "char":
		return genPrim{"rune", "host.Char", genWidth32, "rune(uint32(%s))", "uint64(uint32(%s))"}, true
	}
	return genPrim{}, false
}
