package render

import "testing"

type FragmentCase struct {
	Name  string
	File  string
	Wants []string
}

func (tc FragmentCase) Check(t *testing.T) {
	RequireFragments(t, Generate(t, genKitchenWit), tc.File, tc.Wants)
}
