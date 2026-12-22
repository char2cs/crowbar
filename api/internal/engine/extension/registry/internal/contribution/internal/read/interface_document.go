package read

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	interfaceFailure = "interface %s: %w"
)

func (r *manifestLoader) provides(
	id extension.ID,
	refs []string,
) (
	provided []interop.Interface,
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
		provided = append(provided, interop.Interface{Ref: ref, Functions: document.Functions, Events: document.Events})
	}
	return provided, nil
}

func used(
	declared manifest.Use,
) string {
	return declared.Iface
}

type interfaceDocument struct {
	Functions []interop.Function `json:"functions"`
	Events    []interop.Event    `json:"events"`
}
