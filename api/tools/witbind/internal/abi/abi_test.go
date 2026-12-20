package abi_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestSupportFiles(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "abi", File: "abi/abi_witbind.go", Wants: []string{"type Result[O any, E any] struct", "func ResourceDtor"}},
		{Name: "tuple", File: "abi/tuple_witbind.go", Wants: []string{"type Tuple2["}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
