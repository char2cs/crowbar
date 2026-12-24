package notice

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type SecretsRemain struct {
	Extension extension.ID
	Entry     string
}

func (s SecretsRemain) Error() string {
	return s.Unwrap().Error()
}

func (s SecretsRemain) Unwrap() error {
	return problem.New(
		problem.Locked,
		s.Extension.String()+" was removed, but its saved passwords and keys could not be erased: "+
			"the system keyring could not be opened. Unlock it and delete the entries starting "+s.Entry,
	)
}
