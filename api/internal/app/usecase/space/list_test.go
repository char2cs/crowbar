package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestListHidesASpaceWhoseDeleteIsUnfinished(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		op   domainoperation.Operation
		want []string
	}{
		{"no operation", domainoperation.Operation{}, []string{"a", "b"}},
		{"running delete", deleteOfB(domainoperation.Running), []string{"a"}},
		{"accepted delete", deleteOfB(domainoperation.Accepted), []string{"a"}},
		{"failed delete", deleteOfB(domainoperation.Failed), []string{"a"}},
		{"lapsed delete", deleteOfB(domainoperation.Lapsed), []string{"a"}},
		{"cancelled delete", deleteOfB(domainoperation.Cancelled), []string{"a", "b"}},
		{"succeeded delete", deleteOfB(domainoperation.Succeeded), []string{"a", "b"}},
		{"other kind", operationOf("b", "thread.create", domainoperation.Running), []string{"a", "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := seeded("a", "b")
			w.operations = []domainoperation.Operation{tc.op}

			got, err := newRig(t, w).List(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tc.want, idsOf(got))
		})
	}
}

func idsOf(
	spaces []domainspace.Space,
) (
	ids []string,
) {
	ids = make([]string, 0, len(spaces))
	for _, held := range spaces {
		ids = append(ids, held.ID)
	}
	return ids
}

func deleteOfB(
	state domainoperation.State,
) domainoperation.Operation {
	return operationOf("b", structure.SpaceDeleteKind, state)
}

func operationOf(
	space string,
	kind domainoperation.Kind,
	state domainoperation.State,
) domainoperation.Operation {
	return domainoperation.Operation{Kind: kind, Space: space, State: state}
}
