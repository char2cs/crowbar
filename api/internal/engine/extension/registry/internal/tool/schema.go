package tool

import (
	"bytes"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	reasonSchemaSyntax = "schema is not valid JSON: %s"
	reasonSchemaRoot   = "schema must be a JSON object"
	reasonSchemaShape  = "schema is not a valid JSON Schema: %s"
	reasonRemoteRef    = "remote reference %s is not allowed"
	schemaLocation     = "crowbar-tool://schema"
)

func checkSchema(
	raw []byte,
) error {
	document, err := decodeSchema(raw)
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(closedLoader(refuseRemote))
	if err = compiler.AddResource(schemaLocation, document); err != nil {
		return invalidf(reasonSchemaShape, err.Error())
	}
	if _, err = compiler.Compile(schemaLocation); err != nil {
		return invalidf(reasonSchemaShape, err.Error())
	}
	return nil
}

func decodeSchema(
	raw []byte,
) (
	document map[string]any,
	err error,
) {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, invalidf(reasonSchemaSyntax, err.Error())
	}
	document, isObject := value.(map[string]any)
	if !isObject {
		return nil, invalid(reasonSchemaRoot)
	}
	return document, nil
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
