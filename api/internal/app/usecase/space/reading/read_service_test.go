package reading_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces     []domainspace.Space
	operations []domainoperation.Operation
}

func (w *world) List(
	_ context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return append([]domainspace.Space(nil), w.spaces...), nil
}

func (w *world) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	return w.spaces[at], nil
}

func (w *world) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return w.operations, nil
}

func (w *world) indexOf(
	id string,
) int {
	for at, held := range w.spaces {
		if held.ID == id {
			return at
		}
	}
	return -1
}

func seeded(
	ids ...string,
) (
	w *world,
) {
	w = &world{}
	for at, id := range ids {
		w.spaces = append(w.spaces, domainspace.Space{ID: id, Name: id, Root: "/" + id, Order: at})
	}
	return w
}

func TestGetRefusesAnEmptyID(t *testing.T) {
	t.Parallel()

	_, err := reading.New(seeded("a"), &world{}).Get(context.Background(), " ")

	require.ErrorIs(t, err, spaceargument.ErrIDEmpty)
}

func TestGetServesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := reading.New(seeded("a"), &world{}).Get(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, "a", got.ID)
}

func TestGetRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := reading.New(seeded("a"), &world{}).Get(context.Background(), "zzz")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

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

			got, err := reading.New(w, w).List(context.Background())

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
