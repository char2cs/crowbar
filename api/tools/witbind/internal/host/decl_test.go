package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

func TestHostDecl(t *testing.T) {
	cases := []render.FragmentCase{
		{Name: "variant primitive payload", File: "i/iface_witbind.go", Wants: []string{"{Name: \"circle\", Payload: host.U32}"}},
		{Name: "declaration order", File: "i/iface_witbind.go", Wants: []string{"tIRec := builder.AddType(\"rec\"", "Payload: tIRec"}},
		{Name: "resource", File: "i/iface_witbind.go", Wants: []string{"builder.AddResource(\"conn\", abi.ResourceDtor)"}},
		{Name: "result of own", File: "i/iface_witbind.go", Wants: []string{"host.Result{Ok: rtIConn.Own(), Err: host.String}", "host.Result{Err: host.String}"}},
		{Name: "enum and flags", File: "i/iface_witbind.go", Wants: []string{"host.Enum{Cases: []string{\"red\", \"green\"}}", "host.Flags{Names: []string{\"read\", \"write\"}}"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}
