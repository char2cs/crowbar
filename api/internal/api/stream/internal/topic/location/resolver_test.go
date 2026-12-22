package location_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/location"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeDirs struct {
	held map[string]string
	err  error
}

func (f fakeDirs) lookup(
	id string,
) (
	string,
	error,
) {
	if f.err != nil {
		return "", f.err
	}
	dir, found := f.held[id]
	if !found {
		return "", problem.ErrNotFound
	}
	return dir, nil
}

func (f fakeDirs) Cwd(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	return f.lookup(id)
}

func (f fakeDirs) Root(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	return f.lookup(id)
}

func TestResolver_LocatesAThreadOrASpace(t *testing.T) {
	boom := errors.New("boom")
	threads := map[string]string{"t1": "/w/feat"}
	spaces := map[string]string{"s1": "/w"}
	tests := []struct {
		name    string
		threads fakeDirs
		spaces  fakeDirs
		id      string
		want    location.Location
		err     error
	}{
		{name: "a thread is where it works", id: "t1", want: location.Location{Thread: true, Root: "/w/feat"}},
		{name: "a space is its root", id: "s1", want: location.Location{Root: "/w"}},
		{name: "an unknown id is not found", id: "nope", err: problem.ErrNotFound},
		{name: "a failing thread lookup fails", id: "s1", threads: fakeDirs{err: boom}, err: boom},
		{name: "a failing space lookup fails", id: "s1", spaces: fakeDirs{err: boom}, err: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.threads.held, tt.spaces.held = threads, spaces

			got, err := location.NewResolver(tt.threads, tt.spaces).Locate(t.Context(), tt.id)

			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
