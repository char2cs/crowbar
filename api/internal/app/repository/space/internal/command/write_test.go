package command_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestWrite_FactCarriesTheSpace(t *testing.T) {
	exec, mem := newExecutor()

	_, err := exec.Create(context.Background(), "s1", "Work", "/work")

	require.NoError(t, err)
	require.Len(t, mem.facts, 1)
	var fact event.Fact
	require.NoError(t, json.Unmarshal(mem.facts[0], &fact))
	assert.Equal(t, event.Name("space.changed"), fact.Name)
	assert.Equal(t, "s1", fact.Target)
	assert.Equal(t, "s1", fact.Space)
	assert.Equal(t, "space", fact.Source)
	assert.NotEmpty(t, fact.ID)
	assert.JSONEq(t, `{"id":"s1","name":"Work","root":"/work","order":0}`, string(fact.Payload))
}

func TestWrite_FailedFactLeavesNoRow(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Name: "Work"})
	mem.failFact = true

	_, err := exec.Rename(context.Background(), "s1", "Home")

	require.ErrorIs(t, err, errAppend)
	assert.Equal(t, "Work", mem.rows[0].Name)
	assert.Empty(t, mem.facts)
}
