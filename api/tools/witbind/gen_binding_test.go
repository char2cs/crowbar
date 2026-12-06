package witbind

import "testing"

func TestGenEmitImported(t *testing.T) {
	cases := []genFragmentCase{
		{name: "implementation interface", file: "i.go", wants: []string{"type I interface {", "Open(ctx context.Context, name string)"}},
		{name: "binding constructor", file: "i.go", wants: []string{"func NewIBinding(", "builder.Build(ctx)"}},
		{name: "instantiate with state", file: "i.go", wants: []string{"host.WithUserState(state)", "missing implementation"}},
		{name: "resource type lookup", file: "i.go", wants: []string{"ExportedType(\"conn\").(*wacogo.TypeResource)"}},
		{name: "method registration", file: "i.go", wants: []string{"\"[method]conn.send\"", "rtIConn.Borrow()"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
