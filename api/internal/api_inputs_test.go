package internal

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/app"
	documentaccess "github.com/char2cs/crowbar/api/internal/app/access/document"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

func fieldNames(
	v any,
) (
	names []string,
) {
	typ := reflect.TypeOf(v)
	names = make([]string, 0, typ.NumField())
	for i := range typ.NumField() {
		names = append(names, typ.Field(i).Name)
	}
	return names
}

func TestAPIInputs_CarryEveryFieldTheAPIDeclares(t *testing.T) {
	tests := map[string]struct {
		api any
		app any
	}{
		"use cases": {crowbarapi.UseCases{}, app.Usecases{}},
		"access":    {crowbarapi.Access{}, app.Access{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, fieldNames(tc.api), fieldNames(tc.app))
		})
	}
}

func TestAPIAccess_HandsOverTheSuppliers(t *testing.T) {
	documents := documentaccess.New(nil, nil, nil, nil, nil, "")
	dispatch := mcpaccess.New(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	got := apiAccess(app.Access{DocumentReader: documents, DocumentAdmitter: documents, RunnerMCP: dispatch, Relay: dispatch})

	require.Same(t, documents, got.DocumentReader)
	require.Same(t, documents, got.DocumentAdmitter)
	assert.Same(t, dispatch, got.RunnerMCP)
	assert.Same(t, dispatch, got.Relay)
}
