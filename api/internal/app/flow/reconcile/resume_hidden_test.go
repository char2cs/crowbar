package reconcile_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestResumeHiddenTargets(t *testing.T) {
	fake := &storedFake{unfinished: []domainoperation.Operation{
		storedOperation(domainoperation.Lapsed, "wt"),
		storedOperation(domainoperation.Lapsed, ""),
		createOperation("t1"),
		innerOperation("add", "wt"),
	}}

	got, err := reconcile.NewResumeHidden(fake).Targets(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []reconcile.ResumeTarget{{Space: spaceID, Folder: "wt"}, {Space: spaceID}}, got)
}

func TestResumeHiddenReportsAListingFailure(t *testing.T) {
	fake := &storedFake{listErr: errors.New("boom")}

	_, err := reconcile.NewResumeHidden(fake).Targets(t.Context())

	assert.Error(t, err)
}
