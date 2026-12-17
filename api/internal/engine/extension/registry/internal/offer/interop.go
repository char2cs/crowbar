package offer

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	versionSeparator   = "@"
	interfaceSeparator = "/"
	interfacesDir      = "interfaces/"
	interfaceSuffix    = ".json"
	interfaceFailure   = "interface %s: %w"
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
		name, _, _ := strings.Cut(ref, versionSeparator)
		_, iface, _ := strings.Cut(name, interfaceSeparator)
		body, failure := r.packages.File(id, interfacesDir+iface+interfaceSuffix)
		if failure != nil {
			return nil, failure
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
