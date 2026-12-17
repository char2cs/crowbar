package folder

import "github.com/google/uuid"

const reservedNamespace = "6f1d3a52-2b8e-4c47-9a0d-5e7b91c4d3a8"

func ReservedID(
	owner Owner,
	space string,
	key Key,
) string {
	name := owner.String() + "\x00" + space + "\x00" + string(key)
	return uuid.NewSHA1(uuid.MustParse(reservedNamespace), []byte(name)).String()
}
