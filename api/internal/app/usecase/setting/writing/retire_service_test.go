package writing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func storedInTwoSpaces() *fakeStore {
	values := map[cell]domainsetting.Value{}
	for _, value := range []domainsetting.Value{
		{Key: gitTabWidth, Space: spaceOne, Raw: "2"},
		{Key: gitTabWidth, Space: spaceTwo, Raw: "8"},
		{Key: gitTree, Space: spaceOne, Raw: "false"},
		{Key: gitTree, Space: spaceTwo, Raw: "false"},
		{Key: gitCompact, Raw: "true"},
	} {
		values[cell{key: value.Key, space: value.Space}] = value
	}
	return &fakeStore{values: values}
}

func TestRetireDeletesDroppedAndMarksRetyped(t *testing.T) {
	t.Parallel()
	store := storedInTwoSpaces()
	retirer := writing.NewRetirer(store)

	for range 2 {
		require.NoError(t, retirer.Retire(context.Background(), gitID,
			[]domainsetting.Key{gitTree}, []domainsetting.Key{gitTabWidth}))
	}

	assert.Equal(t, map[cell]domainsetting.Value{
		{key: gitTabWidth, space: spaceOne}: {Key: gitTabWidth, Space: spaceOne, Reset: true},
		{key: gitTabWidth, space: spaceTwo}: {Key: gitTabWidth, Space: spaceTwo, Reset: true},
		{key: gitCompact}:                   {Key: gitCompact, Raw: "true"},
	}, store.values)
}

func TestRetireReturnsTheStoreError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		spoil   func(store *fakeStore)
		dropped []domainsetting.Key
		retyped []domainsetting.Key
	}{
		{name: "listing", spoil: func(s *fakeStore) { s.listErr = errStore }, retyped: []domainsetting.Key{gitTree}},
		{name: "marking", spoil: func(s *fakeStore) { s.setErr = errStore }, retyped: []domainsetting.Key{gitTree}},
		{name: "deleting", spoil: func(s *fakeStore) { s.deleteErr = errStore }, dropped: []domainsetting.Key{gitTree}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store := storedInTwoSpaces()
			tc.spoil(store)

			err := writing.NewRetirer(store).Retire(context.Background(), gitID, tc.dropped, tc.retyped)

			require.ErrorIs(t, err, errStore)
		})
	}
}
