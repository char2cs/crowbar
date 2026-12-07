package tool

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	reasonSchemaSyntax = "schema is not valid JSON: %s"
	reasonSchemaTrail  = "schema holds more than one JSON value"
	reasonSchemaRoot   = "schema must be a JSON object"
	reasonSchemaShape  = "schema %s: %s"
	reasonNotSchema    = "must be an object or a boolean"
	reasonNotObject    = "must be an object of schemas"
	reasonNotList      = "must be a non-empty array of schemas"
	reasonBadType      = "must be a JSON Schema type name or an array of distinct ones"
	reasonBadRequired  = "must be an array of distinct strings"
	reasonBadNumber    = "must be a number"
	reasonBadCount     = "must be a non-negative integer"
	reasonBadEnum      = "must be a non-empty array"
)

func checkSchema(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var root any
	if err := decoder.Decode(&root); err != nil {
		return invalidf(reasonSchemaSyntax, err.Error())
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return invalid(reasonSchemaTrail)
	}
	object, isObject := root.(map[string]any)
	if !isObject {
		return invalid(reasonSchemaRoot)
	}
	return checkObject("#", object)
}

func checkSubschema(
	path string,
	node any,
) error {
	if _, isBool := node.(bool); isBool {
		return nil
	}
	object, isObject := node.(map[string]any)
	if !isObject {
		return shapeError(path, reasonNotSchema)
	}
	return checkObject(path, object)
}

func checkObject(
	path string,
	object map[string]any,
) error {
	keywords := make([]string, 0, len(object))
	for keyword := range object {
		keywords = append(keywords, keyword)
	}
	slices.Sort(keywords)
	for _, keyword := range keywords {
		if err := checkKeyword(path+"/"+keyword, keyword, object[keyword]); err != nil {
			return err
		}
	}
	return nil
}

func checkKeyword(
	path string,
	keyword string,
	value any,
) error {
	return checkerOf(keyword)(path, value)
}

func checkerOf(keyword string) func(string, any) error {
	switch keyword {
	case "items", "additionalProperties", "additionalItems", "not", "if", "then", "else", "contains", "propertyNames":
		return checkSubschema
	case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
		return checkSchemaMap
	case "allOf", "anyOf", "oneOf", "prefixItems":
		return checkSchemaList
	case "type":
		return checkType
	case "required":
		return checkStringList
	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf":
		return checkNumber
	case "minLength", "maxLength", "minItems", "maxItems", "minProperties", "maxProperties":
		return checkCount
	case "enum":
		return checkEnum
	default:
		return checkAny
	}
}

func checkAny(
	_ string,
	_ any,
) error {
	return nil
}

func checkSchemaMap(
	path string,
	value any,
) error {
	members, isObject := value.(map[string]any)
	if !isObject {
		return shapeError(path, reasonNotObject)
	}
	names := make([]string, 0, len(members))
	for name := range members {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if err := checkSubschema(path+"/"+name, members[name]); err != nil {
			return err
		}
	}
	return nil
}

func checkSchemaList(
	path string,
	value any,
) error {
	items, isList := value.([]any)
	if !isList || len(items) == 0 {
		return shapeError(path, reasonNotList)
	}
	for index, item := range items {
		if err := checkSubschema(fmt.Sprintf("%s/%d", path, index), item); err != nil {
			return err
		}
	}
	return nil
}

func checkType(
	path string,
	value any,
) error {
	if name, isName := value.(string); isName {
		return requireTypeName(path, name)
	}
	names, isList := value.([]any)
	if !isList || len(names) == 0 {
		return shapeError(path, reasonBadType)
	}
	seen := make([]string, 0, len(names))
	for _, entry := range names {
		name, isName := entry.(string)
		if !isName || slices.Contains(seen, name) {
			return shapeError(path, reasonBadType)
		}
		if err := requireTypeName(path, name); err != nil {
			return err
		}
		seen = append(seen, name)
	}
	return nil
}

func requireTypeName(
	path string,
	name string,
) error {
	switch name {
	case "null", "boolean", "object", "array", "number", "integer", "string":
		return nil
	default:
		return shapeError(path, reasonBadType)
	}
}

func checkStringList(
	path string,
	value any,
) error {
	entries, isList := value.([]any)
	if !isList {
		return shapeError(path, reasonBadRequired)
	}
	seen := make([]string, 0, len(entries))
	for _, entry := range entries {
		name, isName := entry.(string)
		if !isName || slices.Contains(seen, name) {
			return shapeError(path, reasonBadRequired)
		}
		seen = append(seen, name)
	}
	return nil
}

func checkNumber(
	path string,
	value any,
) error {
	if _, isNumber := value.(float64); !isNumber {
		return shapeError(path, reasonBadNumber)
	}
	return nil
}

func checkCount(
	path string,
	value any,
) error {
	number, isNumber := value.(float64)
	isWhole := isNumber && number >= 0 && number == math.Trunc(number)
	if !isWhole {
		return shapeError(path, reasonBadCount)
	}
	return nil
}

func checkEnum(
	path string,
	value any,
) error {
	entries, isList := value.([]any)
	if !isList || len(entries) == 0 {
		return shapeError(path, reasonBadEnum)
	}
	return nil
}

func shapeError(
	path string,
	reason string,
) error {
	return invalidf(reasonSchemaShape, path, reason)
}

func invalid(reason string) error {
	return model.Invalid{Reason: reason}
}

func invalidf(
	format string,
	args ...any,
) error {
	return model.Invalid{Reason: fmt.Sprintf(format, args...)}
}
