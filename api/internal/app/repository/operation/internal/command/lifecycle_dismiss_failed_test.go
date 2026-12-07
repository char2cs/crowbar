package command

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestDismissFailed(t *testing.T) {
	t.Parallel()

	const (
		matching = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d010"
		elsewhre = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d011"
		otherSub = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d012"
		running  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d013"
	)
	ops, _ := newOps(t)
	clock := newClock()
	cause := errors.New("boom")
	otherKind := withID(testSpec(elsewhre), elsewhre)
	otherKind.Kind = "git.merge"
	otherSubject := withID(testSpec(otherSub), otherSub)
	otherSubject.Subject.Folder = "folder-2"
	for _, spec := range []Spec{testSpec(matching), otherKind, otherSubject} {
		_, err := Record(context.Background(), ops, clock, spec, cause)
		require.NoError(t, err)
	}
	mustStart(t, ops, clock, testSpec(running))

	err := DismissFailed(context.Background(), ops, clock, testKind, testSpec("").Subject)

	require.NoError(t, err)
	assert.True(t, mustFind(t, ops, matching).Dismissed)
	assert.False(t, mustFind(t, ops, elsewhre).Dismissed)
	assert.False(t, mustFind(t, ops, otherSub).Dismissed)
	assert.Equal(t, domainoperation.Running, mustFind(t, ops, running).State)
	assert.False(t, mustFind(t, ops, running).Dismissed)
}
