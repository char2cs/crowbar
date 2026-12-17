package contribution

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	versionSeparator = "@"
	interfaceFailure = "interface %s: %w"
)

type interfaceDocument struct {
	Functions []Function `json:"functions"`
	Events    []Event    `json:"events"`
}

func (r *Reader) provides(
	id domain.ExtensionID,
	refs []string,
) (
	provided []Interface,
	err error,
) {
	for _, ref := range refs {
		body, failure := r.packages.File(id, manifest.InterfaceFile(ref))
		if failure != nil {
			return nil, fmt.Errorf(interfaceFailure, ref, failure)
		}
		var document interfaceDocument
		if failure := json.Unmarshal(body, &document); failure != nil {
			return nil, fmt.Errorf(interfaceFailure, ref, failure)
		}
		provided = append(provided, Interface{Ref: ref, Functions: document.Functions, Events: document.Events})
	}
	return provided, nil
}

func used(
	declared manifest.Use,
) string {
	return declared.Iface
}

func useCapability(
	declared manifest.Use,
) grant.Capability {
	name, _, _ := strings.Cut(declared.Iface, versionSeparator)
	return grant.Use(name)
}
