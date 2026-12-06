package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestConstructor(t *testing.T) {
	RunPackageCases(t, gorule.Constructor, []Case{
		Body("stateless struct", "type Empty struct{}\n\nfunc NewEmpty() *Empty { return &Empty{} }\n", At(3)),
		Body("struct with state is fine", "type Full struct{ a int }\n\nfunc NewFull() *Full { return &Full{} }\n"),
		Body("method named New is skipped", "type Empty struct{}\n\nfunc (e Empty) NewThing() Empty { return e }\n"),
		Body("function without New prefix", "type Empty struct{}\n\nfunc Make() Empty { return Empty{} }\n"),
		{
			Name: "type declared in another file",
			Files: map[string]string{
				"empty.go": "package p\n\ntype Empty struct{}\n",
				"make.go":  "package p\n\nfunc NewEmpty() Empty { return Empty{} }\n",
			},
			Want: []string{"make.go:3"},
		},
		Body("no results", "func NewThing() {}\n"),
	})
}
