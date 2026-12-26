package session_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestAssign_YieldsTheRowOfTheDomainFunction(t *testing.T) {
	var st ledger.State

	got, gotErr := session.Assign(st, "claude", "s-1")
	want, wantErr := ledger.Assign(st, "claude", "s-1")

	assert.Equal(t, wantErr, gotErr)
	assert.Equal(t, want.Kind, got.Kind)
	assert.JSONEq(t, string(want.Body), string(got.Body))
}
