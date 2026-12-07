package main

import "testing"

func TestGenSupportFiles(t *testing.T) {
	cases := []genFragmentCase{
		{name: "abi", file: "abi_witbind.go", wants: []string{"type Result[O any, E any] struct", "func resourceDtor"}},
		{name: "tuple", file: "tuple_witbind.go", wants: []string{"type Tuple2["}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
