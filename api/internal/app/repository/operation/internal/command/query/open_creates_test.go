package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	openCreate   = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d401"
	failedCreate = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d402"
	openOther    = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d403"
)

func TestOpenCreates(t *testing.T) {
	t.Parallel()

	tests := []openCreatesCase{
		{name: "only open thread.create operations", want: []string{openCreate}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type openCreatesCase struct {
	name string
	want []string
}

func (c openCreatesCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	kinds := map[string]domainoperation.Kind{
		openCreate:   domainoperation.ThreadCreate,
		failedCreate: domainoperation.ThreadCreate,
		openOther:    spy.TestKind,
	}
	for id, kind := range kinds {
		spec := spy.TestSpec(id)
		spec.Kind = kind
		spec.Subject.Folder = "folder-" + id
		spy.MustStart(t, ops, clock, spec)
	}
	_, err := finish.Fail(context.Background(), ops, clock, failedCreate, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)

	got, err := query.OpenCreates(context.Background(), ops)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
