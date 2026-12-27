package host_test

import (
	"strconv"
	"strings"
	"testing"
)

func TestEmit(t *testing.T) {
	cases := []fragmentCase{
		{Name: "result in memory", File: "i/iface_witbind.go", Wants: []string{"outPtr, err := a.Alloc(4, 12)", "stack[0] = uint64(outPtr)"}},
		{Name: "flat result", File: "i/iface_witbind.go", Wants: []string{"return abi.LowerFlatU32(a, out, result)"}},
		{Name: "borrowed self", File: "i/iface_witbind.go", Wants: []string{"LiftFlatBorrowIConn(a, in)", "p0.Send(ctx, p1)"}},
		{Name: "every call enters crowbar first", File: "i/iface_witbind.go", Wants: []string{
			"func wrapIOpen(ctx context.Context, cc *host.CallContext, h *host.ComponentInstance, stack []uint64) error {\n\tdefer abi.EnterHost(ctx)()\n",
			"func wrapIIConnSend(ctx context.Context, cc *host.CallContext, h *host.ComponentInstance, stack []uint64) error {\n\tdefer abi.EnterHost(ctx)()\n",
		}},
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
	requireFragments(t, generateWit(t, wit), "i/iface_witbind.go", []string{"base := uint32(stack[0])", "abi.LoadMemU32(a, base+64)"})
}
