package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestConstructor(t *testing.T) {
	ruletest.RunPackageCases(t, design.Constructor, []ruletest.Case{
		ruletest.Body("stateless struct", "type Empty struct{}\n\nfunc NewEmpty() *Empty { return &Empty{} }\n", ruletest.At(3)),
		ruletest.Body("struct with state is fine", "type Full struct{ a int }\n\nfunc NewFull() *Full { return &Full{} }\n"),
		ruletest.Body("method named New is skipped", "type Empty struct{}\n\nfunc (e Empty) NewThing() Empty { return e }\n"),
		ruletest.Body("function without New prefix", "type Empty struct{}\n\nfunc Make() Empty { return Empty{} }\n"),
		{
			Name: "type declared in another file",
			Files: map[string]string{
				"empty.go": "package p\n\ntype Empty struct{}\n",
				"make.go":  "package p\n\nfunc NewEmpty() Empty { return Empty{} }\n",
			},
			Want: []string{"make.go:3"},
		},
		ruletest.Body("no results", "func NewThing() {}\n"),
	})
}
