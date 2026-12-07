package main

import "testing"

const genKitchenWit = `
interface i {
  record rec { a: u8, b: string }
  variant shape { dot, circle(u32), named(rec) }
  enum color { red, green }
  flags perm { read, write }
  resource conn { send: func(data: list<u8>) -> u32; }
  open: func(name: string) -> result<conn, string>;
  paint: func(c: color, p: perm, s: shape, o: option<rec>, t: tuple<u8, string>, l: list<rec>) -> result<_, string>;
}
world w { import i; }
`

type genFragmentCase struct {
	name  string
	file  string
	wants []string
}

func (tc genFragmentCase) check(t *testing.T) {
	requireFragments(t, generateWit(t, genKitchenWit), tc.file, tc.wants)
}

func TestGenEmitTypes(t *testing.T) {
	cases := []genFragmentCase{
		{name: "record struct", file: "i_witbind.go", wants: []string{"type IRec struct {\n\tA uint8\n\tB string\n}"}},
		{name: "variant with primitive payload", file: "i_witbind.go", wants: []string{"type IShapeCircle struct{ Value uint32 }"}},
		{name: "enum consts", file: "i_witbind.go", wants: []string{"type IColor uint32", "IColorGreen"}},
		{name: "flags consts", file: "i_witbind.go", wants: []string{"IPermRead IPerm = 1 << iota"}},
		{name: "resource with drop", file: "i_witbind.go", wants: []string{"type IConn interface {", "Drop(ctx context.Context) error"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
