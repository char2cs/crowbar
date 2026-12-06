package gorule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule"
)

func TestTypeFile(t *testing.T) {
	RunFileCases(t, gorule.TypeFile, []Case{
		{Name: "matching name is fine", Files: map[string]string{"user_store.go": "package p\n\ntype UserStore struct{}\n"}},
		{Name: "wrong name", Files: map[string]string{"store.go": "package p\n\ntype UserStore struct{}\n"}, Want: []string{"store.go:3"}},
		{Name: "two types", Files: map[string]string{"a.go": "package p\n\ntype A struct{}\ntype B struct{}\n"}, Want: []string{"a.go:4"}},
		{Name: "grouped types", Files: map[string]string{"a.go": "package p\n\ntype (\n\tA struct{}\n\tB struct{}\n)\n"}, Want: []string{"a.go:5"}},
		{Name: "acronym name", Files: map[string]string{"http_server.go": "package p\n\ntype HTTPServer struct{}\n"}},
		{Name: "entry file without a type", Files: map[string]string{"p.go": "package p\n\nfunc F() {}\n"}},
		{Name: "test files are skipped", Files: map[string]string{"a_test.go": "package p\n\ntype A struct{}\ntype B struct{}\n"}},
	})
}
