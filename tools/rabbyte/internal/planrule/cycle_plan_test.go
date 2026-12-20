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
