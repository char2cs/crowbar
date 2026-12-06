package witbind

import (
	"strconv"
	"strings"
	"testing"
)

func TestGenEmitWrapper(t *testing.T) {
	cases := []genFragmentCase{
		{name: "result in memory", file: "i.go", wants: []string{"outPtr, err := a.alloc(4, 12)", "stack[0] = uint64(outPtr)"}},
		{name: "flat result", file: "i.go", wants: []string{"return lowerFlatU32(a, out, result)"}},
		{name: "borrowed self", file: "i.go", wants: []string{"liftFlatBorrowIConn(a, in)", "p0.Send(ctx, p1)"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestGenEmitWrapperManyParams(t *testing.T) {
	var params []string
	for index := range 17 {
		params = append(params, "p"+strconv.Itoa(index)+": u32")
	}
	wit := "interface i { big: func(" + strings.Join(params, ", ") + "); }\nworld w { import i; }"
	requireFragments(t, generateWit(t, wit), "i.go", []string{"base := uint32(stack[0])", "loadMemU32(a, base+64)"})
}
