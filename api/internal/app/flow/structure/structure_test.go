package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

func TestNewBuildsEveryFlow(t *testing.T) {
	flows := structure.New(structure.Deps{})

	for _, flow := range []any{flows.Read, flows.Create, flows.Rename, flows.Move, flows.Order, flows.Delete, flows.Space, flows.Due, flows.Retry} {
		assert.NotNil(t, flow)
	}
}
