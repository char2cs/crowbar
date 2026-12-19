package wrapper_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestEmit(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "result in memory", File: "i/iface_witbind.go", Wants: []string{"outPtr, err := a.Alloc(4, 12)", "stack[0] = uint64(outPtr)"}},
		{Name: "flat result", File: "i/iface_witbind.go", Wants: []string{"return abi.LowerFlatU32(a, out, result)"}},
		{Name: "borrowed self", File: "i/iface_witbind.go", Wants: []string{"LiftFlatBorrowIConn(a, in)", "p0.Send(ctx, p1)"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}

func TestEmitWrapperManyParams(t *testing.T) {
	var params []string
	for index := range 17 {
		params = append(params, "p"+strconv.Itoa(index)+": u32")
	}
	wit := "interface i { big: func(" + strings.Join(params, ", ") + "); }\nworld w { import i; }"
	render.RequireFragments(t, render.Generate(t, wit), "i/iface_witbind.go", []string{"base := uint32(stack[0])", "abi.LoadMemU32(a, base+64)"})
}
