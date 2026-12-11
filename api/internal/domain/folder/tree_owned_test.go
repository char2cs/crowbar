package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestTree_OwnedBy(t *testing.T) {
	tests := []struct {
		name  string
		owner string
		want  []string
	}{
		{"an extension's folders", gitOwner, []string{"repo", "wt-a", "wt-b"}},
		{"another extension's folders", flowOwner, []string{"repo2", "run-1"}},
		{"the user's folders", userOwner, []string{"u-deep", "u-ideas", "u-in"}},
		{"an extension with none", "ghost", nil},
	}
	tree := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, folderIDs(tree.OwnedBy(owner(t, tc.owner))))
		})
	}
}

func folderIDs(
	folders []folder.Folder,
) (
	got []string,
) {
	for _, stored := range folders {
		got = append(got, stored.ID)
	}
	return got
}

func TestTree_Owned(t *testing.T) {
	tests := []struct {
		name  string
		owner string
		key   folder.Key
		want  string
	}{
		{"a key of the owner", gitOwner, "key:wt-a", "wt-a"},
		{"a key of another owner", flowOwner, "key:wt-a", ""},
		{"an unknown key", gitOwner, "key:none", ""},
	}
	tree := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := tree.Owned(owner(t, tc.owner), tc.key)

			assert.Equal(t, tc.want != "", found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}
