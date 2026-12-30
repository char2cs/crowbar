package manifest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func Parse(data []byte) (
	parsed Manifest,
	err error,
) {
	if err = world.Gate(data); err != nil {
		return Manifest{}, err
	}
	if parsed, err = decode(data); err != nil {
		return Manifest{}, err
	}
	if err = validate(parsed); err != nil {
		return Manifest{}, err
	}
	return parsed, nil
}

func InterfaceFile(
	reference string,
) string {
	return interop.InterfaceFile(reference)
}

func HostCommands() []string {
	return open.HostCommands()
}

func FlowKey(
	index int,
	field string,
) string {
	return refuse.Indexed(refuse.Member(refuse.KeyContrib, "flows"), index, field)
}
