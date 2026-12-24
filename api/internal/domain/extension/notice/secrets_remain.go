package notice

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type SecretsRemain struct {
	Extension extension.ID
	Entry     string
}

func (s SecretsRemain) Error() string {
	return s.Extension.String() + " was removed. Passwords or keys it saved may still be in the system keyring, " +
		"because it could not be opened. Unlock it and delete the entries starting " + s.Entry
}
