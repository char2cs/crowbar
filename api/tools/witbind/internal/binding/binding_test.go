package binding_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestEmitImported(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "implementation interface", File: "i/iface_witbind.go", Wants: []string{"type Host interface {", "Open(ctx context.Context, name string)"}},
		{Name: "binding constructor", File: "i/iface_witbind.go", Wants: []string{"func NewBinding(", "builder.Build(ctx)"}},
		{Name: "instantiate with state", File: "i/iface_witbind.go", Wants: []string{"host.WithUserState(state)", "missing implementation"}},
		{Name: "resource type lookup", File: "i/iface_witbind.go", Wants: []string{"ExportedType(\"conn\").(*wacogo.TypeResource)"}},
		{Name: "method registration", File: "i/iface_witbind.go", Wants: []string{"\"[method]conn.send\"", "rtIConn.Borrow()"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
