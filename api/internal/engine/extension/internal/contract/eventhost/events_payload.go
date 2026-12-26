package eventhost

import (
	"bytes"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	payloadLocation = "crowbar-event://schema"
	payloadFailure  = "event payload: %s"
	schemaFailure   = "event schema: %s"
)

func checkPayload(
	schema []byte,
	payload []byte,
) (
	err error,
) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		return fault.Failed{Reason: fmt.Sprintf(schemaFailure, err)}
	}
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	if err = compiler.AddResource(payloadLocation, document); err != nil {
		return fault.Failed{Reason: fmt.Sprintf(schemaFailure, err)}
	}
	compiled, err := compiler.Compile(payloadLocation)
	if err != nil {
		return fault.Failed{Reason: fmt.Sprintf(schemaFailure, err)}
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(payload))
	if err != nil {
		return fault.Invalid{Reason: fmt.Sprintf(payloadFailure, err)}
	}
	if err = compiled.Validate(value); err != nil {
		return fault.Invalid{Reason: fmt.Sprintf(payloadFailure, err)}
	}
	return nil
}
