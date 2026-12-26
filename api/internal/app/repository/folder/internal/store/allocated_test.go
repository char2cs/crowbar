package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func allocatedFixture(
	t *testing.T,
) Fixture {
	t.Helper()
	f := Open(t)
	held := ledger.NewAggregate(TestSpace)
	held.Allocations = []record.AllocationRecord{
		{Space: TestSpace, Path: "/b", Extension: "git"},
		{Space: TestSpace, Path: "/a", Extension: "git"},
		{Space: TestSpace, Path: "/c", Extension: "flow"},
	}
	require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), held, 1))
	return f
}

func TestStore_AllocatedPaths(t *testing.T) {
	tests := []struct {
		name      string
		space     string
		extension string
		want      []string
	}{
		{"its own paths in order", TestSpace, "git", []string{"/a", "/b"}},
		{"another extension", TestSpace, "flow", []string{"/c"}},
		{"another space", "elsewhere", "git", []string{}},
	}
	f := allocatedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.Store.AllocatedPaths(context.Background(), tc.space, tc.extension)

			require.NoError(t, err)
			assert.Equal(t, tc.want, append([]string{}, got...))
		})
	}
}

func TestStore_IsAllocated(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		path      string
		want      bool
	}{
		{"its own path", "git", "/a", true},
		{"a path of another extension", "git", "/c", false},
		{"an unknown path", "git", "/z", false},
	}
	f := allocatedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.Store.IsAllocated(context.Background(), TestSpace, tc.extension, tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
