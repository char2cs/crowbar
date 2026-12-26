package planrule_test

import "testing"

func TestCyclePlan(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "two package cycle",
			body: `{"imports":{"api/internal/core/a":["api/internal/core/b"],"api/internal/core/b":["api/internal/core/a"]}}`,
			want: "import cycle api/internal/core/a -> api/internal/core/b -> api/internal/core/a",
		},
		{
			name: "three package cycle",
			body: `{"imports":{"api/internal/core/a":["api/internal/core/b"],"api/internal/core/b":["api/internal/core/c"],"api/internal/core/c":["api/internal/core/a"]}}`,
			want: "import cycle",
		},
		{
			name: "package importing itself",
			body: `{"imports":{"api/internal/core/a":["api/internal/core/a"]}}`,
			want: "import cycle api/internal/core/a -> api/internal/core/a",
		},
		{
			name: "script folder cycles are left to the file level check",
			body: `{"folders":{"app/panes/src/lib":["a.ts","c.ts"],"app/panes/src/features":["b.tsx","d.tsx"]},"imports":{"app/panes/src/lib":["app/panes/src/features"],"app/panes/src/features":["app/panes/src/lib"]}}`,
		},
		{
			name: "go folder cycle is judged beside script folders",
			body: `{"folders":{"api/internal/core/a":["a.go"],"app/panes/src/lib":["a.ts"]},"imports":{"api/internal/core/a":["api/internal/core/b","app/panes/src/lib"],"api/internal/core/b":["api/internal/core/a"]}}`,
			want: "import cycle api/internal/core/a -> api/internal/core/b -> api/internal/core/a",
		},
		{
			name: "diamond is not a cycle",
			body: `{"imports":{"api/internal/core/a":["api/internal/core/b","api/internal/core/c"],"api/internal/core/b":["api/internal/core/d"],"api/internal/core/c":["api/internal/core/d"]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertContains(t, runPlan(t, tt.body), tt.want)
		})
	}
}
