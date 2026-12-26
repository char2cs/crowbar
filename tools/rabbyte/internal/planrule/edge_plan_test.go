package planrule_test

import "testing"

func TestEdgePlan(t *testing.T) {
	const stages = "api/internal/engine/agent/internal/"
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "core imports an adapter",
			body: `{"imports":{"api/internal/core/config":["api/internal/adapter/store"]}}`,
			want: "core imports domain and core only",
		},
		{
			name: "adapter imports a domain package",
			body: `{"imports":{"api/internal/adapter/store":["api/internal/domain/space"]}}`,
		},
		{
			name: "stage sub-package imports a sibling sub-package",
			body: `{"imports":{"` + stages + `thread/a":["` + stages + `thread/b"]}}`,
			want: "agent stage thread may import only",
		},
		{
			name: "stage imports a port sub-package",
			body: `{"imports":{"` + stages + `thread":["api/internal/engine/agent/port/lifecycle"]}}`,
		},
		{
			name: "stage imports an internal package of its own stage from a sub-package",
			body: `{"imports":{"` + stages + `thread/a":["` + stages + `thread/internal/x"]}}`,
			want: "agent stage thread may import only",
		},
		{
			name: "folders outside api are not judged",
			body: `{"imports":{"app/panes/src/lib":["app/panes/src/features"]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertContains(t, runPlan(t, tt.body), tt.want)
		})
	}
}
