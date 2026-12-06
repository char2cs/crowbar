package witbind

import "testing"

type witOrderCase struct {
	name       string
	items      []int
	deps       func(int) []int
	want       []int
	wantCyclic bool
}

func (tc witOrderCase) check(t *testing.T) {
	got, isCyclic := witOrder(tc.items, tc.deps)
	if isCyclic != tc.wantCyclic {
		t.Fatalf("cyclic = %v, want %v", isCyclic, tc.wantCyclic)
	}
	if len(got) != len(tc.want) {
		t.Fatalf("order = %v, want %v", got, tc.want)
	}
	for i := range got {
		if got[i] != tc.want[i] {
			t.Fatalf("order = %v, want %v", got, tc.want)
		}
	}
}

func TestWitOrder(t *testing.T) {
	graph := map[int][]int{1: {2}, 2: {3}, 3: nil, 4: {9}}
	deps := func(n int) []int { return graph[n] }
	cyclic := map[int][]int{1: {2}, 2: {1}}
	cases := []witOrderCase{
		{name: "dependencies first", items: []int{1, 2, 3}, deps: deps, want: []int{3, 2, 1}},
		{name: "source order for unrelated", items: []int{3, 4}, deps: deps, want: []int{3, 4}},
		{name: "non members ignored", items: []int{4}, deps: deps, want: []int{4}},
		{name: "cycle", items: []int{1, 2}, deps: func(n int) []int { return cyclic[n] }, wantCyclic: true},
		{name: "empty", deps: deps},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
