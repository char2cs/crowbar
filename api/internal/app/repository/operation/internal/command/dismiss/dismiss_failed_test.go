package dismiss_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	startpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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
	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	cause := errors.New("boom")
	otherKind := spy.WithID(spy.TestSpec(elsewhre), elsewhre)
	otherKind.Kind = "git.merge"
	otherSubject := spy.WithID(spy.TestSpec(otherSub), otherSub)
	otherSubject.Subject.Folder = "folder-2"
	for _, spec := range []fact.Spec{spy.TestSpec(matching), otherKind, otherSubject} {
		_, err := startpkg.Record(context.Background(), ops, clock, spec, cause)
		require.NoError(t, err)
	}
	spy.MustStart(t, ops, clock, spy.TestSpec(running))

	err := dismiss.DismissFailed(context.Background(), ops, clock, spy.TestKind, spy.TestSpec("").Subject)

	require.NoError(t, err)
	assert.True(t, spy.MustFind(t, ops, matching).Dismissed)
	assert.False(t, spy.MustFind(t, ops, elsewhre).Dismissed)
	assert.False(t, spy.MustFind(t, ops, otherSub).Dismissed)
	assert.Equal(t, domainoperation.Running, spy.MustFind(t, ops, running).State)
	assert.False(t, spy.MustFind(t, ops, running).Dismissed)
}
