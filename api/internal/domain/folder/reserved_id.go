package folder

import "github.com/google/uuid"

var reservedNamespace = uuid.MustParse("6f1d3a52-2b8e-4c47-9a0d-5e7b91c4d3a8")

func ReservedID(
	owner Owner,
	space string,
	key Key,
) string {
	name := owner.String() + "\x00" + space + "\x00" + string(key)
	return uuid.NewSHA1(reservedNamespace, []byte(name)).String()
}
