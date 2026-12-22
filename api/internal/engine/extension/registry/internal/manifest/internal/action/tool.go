package action

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	toolJoiner       = '_'
	toolsDir         = "tools/"
	reasonToolName   = "must start with a lowercase letter and use lowercase letters, digits and underscores"
	reasonToolCount  = "at most %d tools"
	reasonToolLength = "id and tool name together exceed %d characters"
	reasonToolDesc   = "must be 1 to %d bytes"
	reasonToolSchema = "must be %s<name>%s"
)

type Tool struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Schema      string `yaml:"schema"`
	ReadOnly    bool   `yaml:"read-only"`
}

func CheckTools(
	extensionID string,
	listing check.Listing,
	tools []Tool,
) error {
	key := refuse.Member(refuse.KeyContrib, "tools")
	if len(tools) > ceiling.MaxToolsPerExtension {
		return refuse.Rejectf(key, reasonToolCount, ceiling.MaxToolsPerExtension)
	}
	names := make([]string, 0, len(tools))
	for index, tool := range tools {
		if err := validateTool(extensionID, listing, refuse.Element(key, index), tool); err != nil {
			return err
		}
		names = append(names, tool.Name)
	}
	return refuse.Duplicate(key, names)
}

func validateTool(
	extensionID string,
	listing check.Listing,
	key string,
	tool Tool,
) error {
	if !check.IsIdentifier(tool.Name, toolJoiner) {
		return refuse.Reject(refuse.Member(key, "name"), reasonToolName)
	}
	if len(extensionID)+len(tool.Name) > ceiling.MaxToolIDLength {
		return refuse.Rejectf(refuse.Member(key, "name"), reasonToolLength, ceiling.MaxToolIDLength)
	}
	if size := len(tool.Description); size == 0 || size > ceiling.MaxToolDescription {
		return refuse.Rejectf(refuse.Member(key, "description"), reasonToolDesc, ceiling.MaxToolDescription)
	}
	return validateToolSchema(listing, refuse.Member(key, "schema"), tool.Schema)
}

func validateToolSchema(
	listing check.Listing,
	key string,
	schema string,
) error {
	name, isTool := strings.CutPrefix(schema, toolsDir)
	stem, isSchema := strings.CutSuffix(name, check.SchemaSuffix)
	wellFormed := isTool && isSchema && stem != ""
	if !wellFormed || !check.IsSafePath(schema) {
		return refuse.Rejectf(key, reasonToolSchema, toolsDir, check.SchemaSuffix)
	}
	return check.RequireFile(listing, key, schema)
}
