package abi_test

import (
	"testing"
)

func TestPrimitiveFile(t *testing.T) {
	cases := []fragmentCase{
		{Name: "bool", File: "abi/primitive_witbind.go", Wants: []string{"func LiftFlatU8(a *Ctx, in *In)", "func StoreMemString(a *Ctx"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
