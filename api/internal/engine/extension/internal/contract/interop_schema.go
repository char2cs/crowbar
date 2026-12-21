package contract

import (
	"bytes"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	reasonSchemaBroken = "schema of %s is unusable: %s"
	reasonPayload      = "args of %s do not match its schema: %s"
	schemaLocation     = "crowbar-interop://input"
)

func validatePayload(
	function registry.Function,
	args string,
) error {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(args)))
	if err != nil {
		return fault.Invalid{Reason: reasonArgs}
	}
	if len(function.Input) == 0 {
		return nil
	}
	schema, err := compileInput(function)
	if err != nil {
		return err
	}
	if err := schema.Validate(value); err != nil {
		return fault.Invalid{Reason: fmt.Sprintf(reasonPayload, function.Name, err.Error())}
	}
	return nil
}

func compileInput(
	function registry.Function,
) (
	schema *jsonschema.Schema,
	err error,
) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(function.Input))
	if err != nil {
		return nil, fault.Failed{Reason: fmt.Sprintf(reasonSchemaBroken, function.Name, err.Error())}
	}
	compiler := jsonschema.NewCompiler()
	if err = compiler.AddResource(schemaLocation, document); err != nil {
		return nil, fault.Failed{Reason: fmt.Sprintf(reasonSchemaBroken, function.Name, err.Error())}
	}
	schema, err = compiler.Compile(schemaLocation)
	if err != nil {
		return nil, fault.Failed{Reason: fmt.Sprintf(reasonSchemaBroken, function.Name, err.Error())}
	}
	return schema, nil
}
