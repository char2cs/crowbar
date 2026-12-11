package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestTree_ThreadSubtree(t *testing.T) {
	tests := []struct {
		name   string
		thread domain.ThreadID
		want   []domain.ThreadID
	}{
		{"a thread with a sub-thread", "t-a", []domain.ThreadID{"t-a", "t-a-sub"}},
		{"a leaf thread", "t-a-sub", []domain.ThreadID{"t-a-sub"}},
		{"a thread nobody placed", "ghost", []domain.ThreadID{"ghost"}},
	}
	tree := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tree.ThreadSubtree(tc.thread))
		})
	}
}

func TestTree_ThreadAncestors(t *testing.T) {
	tree := folder.Load(testSpace, nil, map[domain.ThreadID]folder.Placement{
		"root":   {},
		"child":  {ParentThread: "root"},
		"leaf":   {ParentThread: "child"},
		"orphan": {ParentThread: "gone"},
		"x":      {ParentThread: "y"},
		"y":      {ParentThread: "x"},
	})
	tests := []struct {
		name   string
		thread domain.ThreadID
		want   []domain.ThreadID
	}{
		{"nearest first", "leaf", []domain.ThreadID{"child", "root"}},
		{"one level", "child", []domain.ThreadID{"root"}},
		{"a top-level thread", "root", nil},
		{"a thread nobody placed", "ghost", nil},
		{"a parent that is not placed", "orphan", []domain.ThreadID{"gone"}},
		{"a parent cycle", "x", []domain.ThreadID{"y"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tree.ThreadAncestors(tc.thread))
		})
	}
}

func TestTree_PathOf(t *testing.T) {
	tree := folder.Load(testSpace, []folder.Folder{
		{ID: "repo", Space: testSpace, Path: "/src/repo"},
		{ID: "wt", Space: testSpace, Parent: "repo", Path: "/src/wt"},
		{ID: "group", Space: testSpace, Parent: "repo"},
		{ID: "bare", Space: testSpace},
		{ID: "a", Space: testSpace, Parent: "b"},
		{ID: "b", Space: testSpace, Parent: "a"},
	}, nil)
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"its own path", "wt", "/src/wt"},
		{"the nearest ancestor's path", "group", "/src/repo"},
		{"no path anywhere above", "bare", ""},
		{"an unknown folder", "ghost", ""},
		{"a parent cycle", "a", ""},
		{"no folder", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tree.PathOf(tc.id))
		})
	}
}
