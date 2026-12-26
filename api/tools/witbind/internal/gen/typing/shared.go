package typing

const (
	AbiPackage  = "abi"
	OpLiftFlat  = "LiftFlat"
	OpLoadMem   = "LoadMem"
	OpLowerFlat = "LowerFlat"
	OpStoreMem  = "StoreMem"
	StringKey   = "String"
	genKeyBool  = "Bool"
	genKeyU8    = "U8"
	genKeyU16   = "U16"
	genKeyU32   = "U32"
	genKeyU64   = "U64"
	genKeyS8    = "S8"
	genKeyS16   = "S16"
	genKeyS32   = "S32"
	genKeyS64   = "S64"
	genKeyF32   = "F32"
	genKeyF64   = "F64"
	genKeyChar  = "Char"
)

func Shared(key string) bool {
	switch key {
	case genKeyBool, genKeyU8, genKeyU16, genKeyU32, genKeyU64, genKeyS8, genKeyS16, genKeyS32, genKeyS64, genKeyF32, genKeyF64, genKeyChar, StringKey:
		return true
	}
	return false
}

func Call(
	op string,
	key string,
) string {
	if Shared(key) {
		return AbiPackage + "." + op + key
	}
	return op + key
}
