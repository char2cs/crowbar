package manifest

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	toolJoiner        = '_'
	toolsDir          = "tools/"
	schemaSuffix      = ".schema.json"
	reasonToolName    = "must start with a lowercase letter and use lowercase letters, digits and underscores"
	reasonToolCount   = "at most %d tools"
	reasonToolLength  = "id and tool name together exceed %d characters"
	reasonToolDesc    = "must be 1 to %d bytes"
	reasonToolSchema  = "must be %s<name>%s"
	reasonToolPathFmt = "tools/<name>.schema.json"
)

func validateTools(parsed Manifest) error {
	tools := parsed.Contributes.Tools
	key := member(keyContrib, "tools")
	if len(tools) > model.MaxToolsPerExtension {
		return rejectf(key, reasonToolCount, model.MaxToolsPerExtension)
	}
	names := make([]string, 0, len(tools))
	for index, tool := range tools {
		if err := validateTool(parsed, element(key, index), tool); err != nil {
			return err
		}
		names = append(names, tool.Name)
	}
	return rejectDuplicate(key, names)
}

func validateTool(
	parsed Manifest,
	key string,
	tool Tool,
) error {
	if !isIdentifier(tool.Name, toolJoiner) {
		return reject(member(key, "name"), reasonToolName)
	}
	if len(parsed.ID)+len(tool.Name) > model.MaxToolIDLength {
		return rejectf(member(key, "name"), reasonToolLength, model.MaxToolIDLength)
	}
	if size := len(tool.Description); size == 0 || size > model.MaxToolDescription {
		return rejectf(member(key, "description"), reasonToolDesc, model.MaxToolDescription)
	}
	return validateToolSchema(parsed, member(key, "schema"), tool.Schema)
}

func validateToolSchema(
	parsed Manifest,
	key string,
	schema string,
) error {
	name, isTool := strings.CutPrefix(schema, toolsDir)
	stem, isSchema := strings.CutSuffix(name, schemaSuffix)
	wellFormed := isTool && isSchema && stem != ""
	if !wellFormed || !isSafePath(schema) {
		return rejectf(key, reasonToolSchema, toolsDir, schemaSuffix)
	}
	return requireFile(parsed, key, schema)
}
