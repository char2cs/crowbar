package abi_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestPrimitiveFile(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "bool", File: "abi/primitive_witbind.go", Wants: []string{"func LiftFlatU8(a *Ctx, in *In)", "func StoreMemString(a *Ctx"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
