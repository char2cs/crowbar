package dismiss_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	startpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

func TestDismissFailed(t *testing.T) {
	t.Parallel()

	const (
		matching = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d010"
		elsewhre = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d011"
		otherSub = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d012"
		running  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d013"
	)
	ops, _ := NewOps(t)
	clock := NewClock()
	cause := errors.New("boom")
	otherKind := WithID(SpecOf(elsewhre), elsewhre)
	otherKind.Kind = "git.merge"
	otherSubject := WithID(SpecOf(otherSub), otherSub)
	otherSubject.Subject.Folder = "folder-2"
	for _, spec := range []fact.Spec{SpecOf(matching), otherKind, otherSubject} {
		_, err := startpkg.Record(context.Background(), ops, clock, spec, cause)
		require.NoError(t, err)
	}
	MustStart(t, ops, clock, SpecOf(running))

	err := dismiss.Failed(context.Background(), ops, clock, TestKind, SpecOf("").Subject)

	require.NoError(t, err)
	assert.True(t, MustFind(t, ops, matching).Dismissed)
	assert.False(t, MustFind(t, ops, elsewhre).Dismissed)
	assert.False(t, MustFind(t, ops, otherSub).Dismissed)
	assert.Equal(t, domainoperation.Running, MustFind(t, ops, running).State)
	assert.False(t, MustFind(t, ops, running).Dismissed)
}

func TestDismissFailedReadsOnlyTheFailuresItCanDismiss(t *testing.T) {
	t.Parallel()

	const (
		matching = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d014"
		unread   = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d015"
	)
	ops, db := NewOps(t)
	clock := NewClock()
	_, err := startpkg.Record(context.Background(), ops, clock, SpecOf(matching), errors.New("boom"))
	require.NoError(t, err)
	MustStart(t, ops, clock, SpecOf(unread))
	require.NoError(t, db.Exec("UPDATE operations SET items = ? WHERE id = ?", "not json", unread).Error)

	err = dismiss.Failed(context.Background(), ops, clock, TestKind, SpecOf("").Subject)

	require.NoError(t, err)
	assert.True(t, MustFind(t, ops, matching).Dismissed)
}
