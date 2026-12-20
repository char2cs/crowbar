package declare_test

import "testing"

func TestGenHostDecl(t *testing.T) {
	cases := []genFragmentCase{
		{name: "variant primitive payload", file: "i_witbind.go", wants: []string{"{Name: \"circle\", Payload: host.U32}"}},
		{name: "declaration order", file: "i_witbind.go", wants: []string{"tIRec := builder.AddType(\"rec\"", "Payload: tIRec"}},
		{name: "resource", file: "i_witbind.go", wants: []string{"builder.AddResource(\"conn\", resourceDtor)"}},
		{name: "result of own", file: "i_witbind.go", wants: []string{"host.Result{Ok: rtIConn.Own(), Err: host.String}", "host.Result{Err: host.String}"}},
		{name: "enum and flags", file: "i_witbind.go", wants: []string{"host.Enum{Cases: []string{\"red\", \"green\"}}", "host.Flags{Names: []string{\"read\", \"write\"}}"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
