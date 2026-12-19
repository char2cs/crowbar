package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestOwnerState_WhatTheOwnerWritesIsStored(t *testing.T) {
	tests := []stateCase{
		{"ready", folder.Ready(), folder.Ready()},
		{"busy keeps its operation", folder.Busy("op-1"), folder.Busy("op-1")},
		{"failed keeps its reason", folder.Failed("boom"), folder.Failed("boom")},
		{"failed clears a stray operation", folder.State{Kind: folder.StateFailed, Operation: "op-1", Reason: "boom"}, folder.Failed("boom")},
		{"ready clears a stray operation", folder.State{Kind: folder.StateReady, Operation: "op-1"}, folder.Ready()},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

type stateCase struct {
	name  string
	given folder.State
	want  folder.State
}

func (tc stateCase) run(
	t *testing.T,
) {
	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.State = tc.given }), nil)

	stored, found := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	require.True(t, found)
	assert.Equal(t, tc.want, stored.State)
}

func TestOwnerState_FailedClearsTheOperationOfABusyFolder(t *testing.T) {
	busy := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.State = folder.Busy("op-1") }), nil)

	got := spy.Settle(t, spy.UpsertOf(t, func(c *commandowner.OwnerUpsert) { c.Spec.State = folder.Failed("timed out") }), &busy)

	stored, _ := spy.TreeOf(t, got).Folder(spy.WorktreeID)
	assert.Equal(t, folder.State{Kind: folder.StateFailed, Reason: "timed out"}, stored.State)
}
