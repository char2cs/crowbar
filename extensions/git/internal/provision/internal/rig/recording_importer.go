package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
)

type recordingImporter struct {
	Requests []intake.ImportRequest
	Key      string
}

func (i *recordingImporter) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.Requests = append(i.Requests, request)
	return i.Key, nil
}
