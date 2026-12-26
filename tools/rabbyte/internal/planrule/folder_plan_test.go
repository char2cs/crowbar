package planrule_test

import "testing"

func TestFolderPlan(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "eight source files",
			body: `{"folders":{"api/internal/core/big":["a.go","b.go","c.go","d.go","e.go","f.go","g.go","h.go"]}}`,
			want: "holds 8 source files",
		},
		{
			name: "seven source files",
			body: `{"folders":{"api/internal/core/ok":["a.go","b.go","c.go","d.go","e.go","f.go","g.go"]}}`,
		},
		{
			name: "single file package",
			body: `{"folders":{"api/internal/core/one":["one.go","one_test.go"]}}`,
			want: "holds a single source file",
		},
		{
			name: "tests are not sources",
			body: `{"folders":{"api/internal/core/two":["a.go","b.go","a_test.go","b_test.go","c_test.go","d_test.go","e_test.go","f_test.go","g_test.go","h_test.go"]}}`,
		},
		{
			name: "empty grouping folder",
			body: `{"folders":{"api/internal/core/group":[],"api/internal/core/group/a":["a.go","b.go"]}}`,
			want: "groups sub-folders",
		},
		{
			name: "internal may group",
			body: `{"folders":{"api/internal/core/x/internal/a":["a.go","b.go"],"api/internal/core/x":["x.go","y.go"]}}`,
		},
		{
			name: "module root may group",
			body: `{"folders":{"api/internal/core/a":["a.go","b.go"],"api/internal/core":["go.mod"]}}`,
		},
		{
			name: "unplanned ancestors are not judged",
			body: `{"folders":{"api/internal/core/deep/a":["a.go","b.go"]}}`,
		},
		{
			name: "bucket folder",
			body: `{"folders":{"api/internal/core/role":["a.go","b.go"]}}`,
			want: "folder name is a bucket",
		},
		{
			name: "bucket ancestor of a planned folder",
			body: `{"folders":{"api/internal/core/util/a":["a.go","b.go"]}}`,
			want: "folder name is a bucket",
		},
		{
			name: "four internal levels",
			body: `{"folders":{"api/internal/a/internal/b/internal/c/internal":["a.go","b.go"]}}`,
			want: "more than 3 internal levels",
		},
		{
			name: "testdata is skipped",
			body: `{"folders":{"api/internal/core/a/testdata":["a.go"]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertContains(t, runPlan(t, tt.body), tt.want)
		})
	}
}
