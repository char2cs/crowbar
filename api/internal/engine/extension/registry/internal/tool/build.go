package tool

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool/internal/schema"
)

const (
	reasonCount     = "tool count %d exceeds %d"
	reasonNameEmpty = "tool name is empty"
	reasonNameLen   = "tool %s: id and name together exceed %d characters"
	reasonDuplicate = "tool %s is declared twice"
	reasonDescSize  = "tool %s: description exceeds %d bytes"
	reasonSchemaBig = "tool %s: schema exceeds %d bytes"
	reasonToolBad   = "tool %s: %s"
)

func Build(
	extensionID string,
	sources []Source,
) (
	definitions []Definition,
	err error,
) {
	if len(sources) > ceiling.MaxToolsPerExtension {
		return nil, invalidf(reasonCount, len(sources), ceiling.MaxToolsPerExtension)
	}
	definitions = make([]Definition, 0, len(sources))
	for _, source := range sources {
		if err = checkSource(extensionID, source, definitions); err != nil {
			return nil, err
		}
		definitions = append(definitions, define(source))
	}
	return definitions, nil
}

func checkSource(
	extensionID string,
	source Source,
	accepted []Definition,
) error {
	if source.Name == "" {
		return invalid(reasonNameEmpty)
	}
	if len(extensionID)+len(source.Name) > ceiling.MaxToolIDLength {
		return invalidf(reasonNameLen, source.Name, ceiling.MaxToolIDLength)
	}
	taken := slices.ContainsFunc(accepted, func(other Definition) bool {
		return other.Name == source.Name
	})
	if taken {
		return invalidf(reasonDuplicate, source.Name)
	}
	return checkBodies(source)
}

func checkBodies(source Source) error {
	if len(source.Description) > ceiling.MaxToolDescription {
		return invalidf(reasonDescSize, source.Name, ceiling.MaxToolDescription)
	}
	if len(source.Schema) > ceiling.MaxToolSchema {
		return invalidf(reasonSchemaBig, source.Name, ceiling.MaxToolSchema)
	}
	if err := schema.Check(source.Schema); err != nil {
		return invalidf(reasonToolBad, source.Name, err.Error())
	}
	return nil
}

func define(source Source) Definition {
	return Definition{
		Name:        source.Name,
		Description: Sanitise(source.Description),
		Schema:      json.RawMessage(slices.Clone(source.Schema)),
		ReadOnly:    source.ReadOnly,
	}
}

func invalid(
	reason string,
) error {
	return fault.Invalid{Reason: reason}
}

func invalidf(
	format string,
	args ...any,
) error {
	return fault.Invalid{Reason: fmt.Sprintf(format, args...)}
}
