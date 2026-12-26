package finding_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

func assertSorted(
	t *testing.T,
	in []finding.Finding,
	want []finding.Finding,
) {
	t.Helper()
	sorted := slices.Clone(in)
	slices.SortFunc(sorted, finding.Compare)
	if !slices.Equal(sorted, want) {
		t.Errorf("got %v want %v", sorted, want)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		in   []finding.Finding
		want []finding.Finding
	}{
		{
			name: "orders by path then line then rule",
			in: []finding.Finding{
				{Path: "b.go", Line: 1, Rule: 1},
				{Path: "a.go", Line: 2, Rule: 9},
				{Path: "a.go", Line: 2, Rule: 3},
				{Path: "a.go", Line: 1, Rule: 5},
			},
			want: []finding.Finding{
				{Path: "a.go", Line: 1, Rule: 5},
				{Path: "a.go", Line: 2, Rule: 3},
				{Path: "a.go", Line: 2, Rule: 9},
				{Path: "b.go", Line: 1, Rule: 1},
			},
		},
		{
			name: "empty stays empty",
			in:   nil,
			want: nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertSorted(t, test.in, test.want)
		})
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name string
		in   []finding.Finding
		want []finding.Finding
	}{
		{
			name: "drops identical findings and orders the rest",
			in: []finding.Finding{
				{Path: "b.go", Line: 1, Rule: 1, Message: "x"},
				{Path: "a.go", Line: 1, Rule: 1, Message: "y"},
				{Path: "b.go", Line: 1, Rule: 1, Message: "x"},
				{Path: "a.go", Line: 1, Rule: 1, Message: "x"},
			},
			want: []finding.Finding{
				{Path: "a.go", Line: 1, Rule: 1, Message: "x"},
				{Path: "a.go", Line: 1, Rule: 1, Message: "y"},
				{Path: "b.go", Line: 1, Rule: 1, Message: "x"},
			},
		},
		{
			name: "empty stays empty",
			in:   nil,
			want: nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertUnique(t, test.in, test.want)
		})
	}
}

func assertUnique(
	t *testing.T,
	in []finding.Finding,
	want []finding.Finding,
) {
	t.Helper()
	if got := finding.Unique(in); !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestStrings(t *testing.T) {
	in := []finding.Finding{{Path: "a/b.go", Line: 2, Rule: 3, Message: "m"}, {Path: "c.go", Line: 1, Rule: 4, Message: "n"}}
	want := []string{"a/b.go:2  rule 3  m", "c.go:1  rule 4  n"}
	if got := finding.Strings(in); !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if got := finding.Strings(nil); len(got) != 0 {
		t.Errorf("got %v want none", got)
	}
}
