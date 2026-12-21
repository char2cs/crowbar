package setting

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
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

func CheckTools(parsed document.Manifest) error {
	tools := parsed.Contributes.Tools
	key := refuse.Member(refuse.KeyContrib, "tools")
	if len(tools) > ceiling.MaxToolsPerExtension {
		return refuse.Rejectf(key, reasonToolCount, ceiling.MaxToolsPerExtension)
	}
	names := make([]string, 0, len(tools))
	for index, tool := range tools {
		if err := validateTool(parsed, refuse.Element(key, index), tool); err != nil {
			return err
		}
		names = append(names, tool.Name)
	}
	return refuse.Duplicate(key, names)
}

func validateTool(
	parsed document.Manifest,
	key string,
	tool document.Tool,
) error {
	if !charset.IsIdentifier(tool.Name, toolJoiner) {
		return refuse.Reject(refuse.Member(key, "name"), reasonToolName)
	}
	if len(parsed.ID)+len(tool.Name) > ceiling.MaxToolIDLength {
		return refuse.Rejectf(refuse.Member(key, "name"), reasonToolLength, ceiling.MaxToolIDLength)
	}
	if size := len(tool.Description); size == 0 || size > ceiling.MaxToolDescription {
		return refuse.Rejectf(refuse.Member(key, "description"), reasonToolDesc, ceiling.MaxToolDescription)
	}
	return validateToolSchema(parsed, refuse.Member(key, "schema"), tool.Schema)
}

func validateToolSchema(
	parsed document.Manifest,
	key string,
	schema string,
) error {
	name, isTool := strings.CutPrefix(schema, toolsDir)
	stem, isSchema := strings.CutSuffix(name, file.SchemaSuffix)
	wellFormed := isTool && isSchema && stem != ""
	if !wellFormed || !file.IsSafePath(schema) {
		return refuse.Rejectf(key, reasonToolSchema, toolsDir, file.SchemaSuffix)
	}
	return file.RequireFile(parsed, key, schema)
}
