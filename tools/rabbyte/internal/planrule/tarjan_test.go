package planrule_test

import (
	"fmt"
	"strings"
	"testing"
)

func ring(size int) string {
	var edges []string
	for index := range size {
		edges = append(edges, fmt.Sprintf(`"n%d":["n%d"]`, index, (index+1)%size))
	}
	return `{"imports":{` + strings.Join(edges, ",") + `}}`
}

func chain(size int) string {
	var edges []string
	for index := range size {
		edges = append(edges, fmt.Sprintf(`"n%d":["n%d"]`, index, index+1))
	}
	return `{"imports":{` + strings.Join(edges, ",") + `}}`
}

func TestStronglyConnectedComponents(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		count int
		want  string
	}{
		{
			name:  "two separate cycles are both reported",
			body:  `{"imports":{"a":["b"],"b":["a"],"c":["d"],"d":["c"]}}`,
			count: 2,
		},
		{
			name:  "a tail into a cycle reports the cycle only",
			body:  `{"imports":{"t":["a"],"a":["b"],"b":["a"]}}`,
			count: 1,
			want:  "import cycle a -> b -> a",
		},
		{
			name:  "the shortest cycle through the smallest member is named",
			body:  `{"imports":{"a":["b","c"],"b":["c"],"c":["a"]}}`,
			count: 1,
			want:  "import cycle a -> c -> a",
		},
		{
			name:  "a long chain has no cycle",
			body:  chain(20000),
			count: 0,
		},
		{
			name:  "a long ring is one cycle",
			body:  ring(20000),
			count: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCycles(t, runPlan(t, tt.body), tt.count, tt.want)
		})
	}
}

func assertCycles(
	t *testing.T,
	lines []string,
	count int,
	want string,
) {
	t.Helper()
	if len(lines) != count {
		t.Fatalf("got %d findings, want %d", len(lines), count)
	}
	if want != "" {
		assertContains(t, lines, want)
	}
}
