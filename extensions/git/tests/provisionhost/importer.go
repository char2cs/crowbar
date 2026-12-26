package provisionhost

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
)

type Importer struct {
	Requests []intake.ImportRequest
	Key      string
}

func (i *Importer) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.Requests = append(i.Requests, request)
	return i.Key, nil
}
