package schema_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool/internal/schema"
)

const objectSchema = `{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`

func checkSchema(document string) error {
	return schema.Check([]byte(document))
}

func TestSchemaValid(t *testing.T) {
	tests := []struct {
		name   string
		schema string
	}{
		{name: "empty object", schema: `{}`},
		{name: "typical", schema: objectSchema},
		{name: "type array", schema: `{"type":["string","null"]}`},
		{name: "nested", schema: `{"type":"object","properties":{"a":{"type":"array","items":{"type":"integer","minimum":1}}}}`},
		{name: "boolean subschema", schema: `{"properties":{"a":true},"additionalProperties":false}`},
		{name: "combinators", schema: `{"anyOf":[{"type":"string"},{"type":"number","multipleOf":0.5}]}`},
		{name: "enum", schema: `{"enum":["a",1,null]}`},
		{name: "counts", schema: `{"type":"string","minLength":1,"maxLength":10}`},
		{name: "definitions", schema: `{"$defs":{"x":{"type":"string"}},"properties":{"a":{"$ref":"#/$defs/x"}}}`},
		{name: "unknown keywords pass", schema: `{"x-vendor":{"anything":[1,2]},"description":"d"}`},
		{name: "surrounding whitespace", schema: " \n{}\n "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, checkSchema(tt.schema))
		})
	}
}

func TestSchemaInvalid(t *testing.T) {
	tests := []struct {
		name   string
		schema string
		reason string
	}{
		{name: "empty", schema: ``, reason: "not valid JSON"},
		{name: "syntax", schema: `{"type":`, reason: "not valid JSON"},
		{name: "two values", schema: `{} {}`, reason: "not valid JSON"},
		{name: "trailing garbage", schema: `{} x`, reason: "not valid JSON"},
		{name: "array root", schema: `[]`, reason: "must be a JSON object"},
		{name: "boolean root", schema: `true`, reason: "must be a JSON object"},
		{name: "unknown type name", schema: `{"type":"text"}`, reason: "'/type'"},
		{name: "type number", schema: `{"type":3}`, reason: "'/type'"},
		{name: "empty type list", schema: `{"type":[]}`, reason: "'/type'"},
		{name: "repeated type", schema: `{"type":["string","string"]}`, reason: "'/type'"},
		{name: "type entry not string", schema: `{"type":["string",1]}`, reason: "'/type'"},
		{name: "properties not object", schema: `{"properties":[]}`, reason: "'/properties'"},
		{name: "property not schema", schema: `{"properties":{"a":"x"}}`, reason: "'/properties/a'"},
		{name: "nested bad type", schema: `{"properties":{"a":{"items":{"type":"x"}}}}`, reason: "'/properties/a/items/type'"},
		{name: "items not schema", schema: `{"items":3}`, reason: "'/items'"},
		{name: "empty anyOf", schema: `{"anyOf":[]}`, reason: "'/anyOf'"},
		{name: "anyOf not list", schema: `{"anyOf":{}}`, reason: "'/anyOf'"},
		{name: "anyOf entry bad", schema: `{"anyOf":[{},1]}`, reason: "'/anyOf/1'"},
		{name: "required not list", schema: `{"required":"a"}`, reason: "'/required'"},
		{name: "required not strings", schema: `{"required":[1]}`, reason: "'/required/0'"},
		{name: "required repeated", schema: `{"required":["a","a"]}`, reason: "'/required'"},
		{name: "minimum not number", schema: `{"minimum":"1"}`, reason: "'/minimum'"},
		{name: "negative count", schema: `{"minLength":-1}`, reason: "'/minLength'"},
		{name: "fractional count", schema: `{"maxItems":1.5}`, reason: "'/maxItems'"},
		{name: "enum not list", schema: `{"enum":"a"}`, reason: "'/enum'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkSchema(tt.schema)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.ErrorContains(t, err, tt.reason)
		})
	}
}
