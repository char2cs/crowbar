package typing

const (
	OpLiftFlat  = "LiftFlat"
	OpLoadMem   = "LoadMem"
	OpLowerFlat = "LowerFlat"
	OpStoreMem  = "StoreMem"
	StringKey   = "String"
	abiPrefix   = "abi."
)

func PrimitiveNames() []string {
	return []string{"bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64", "f32", "f64", "char", "string"}
}

func Shared(key string) bool {
	for _, name := range PrimitiveNames() {
		if Exported(name) == key {
			return true
		}
	}
	return false
}

func Call(
	op string,
	key string,
) string {
	if Shared(key) {
		return abiPrefix + op + key
	}
	return op + key
}
