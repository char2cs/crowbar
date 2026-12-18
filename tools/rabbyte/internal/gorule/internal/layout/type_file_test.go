package layout_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/layout"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestTypeFile(t *testing.T) {
	ruletest.RunFileCases(t, layout.TypeFile, []ruletest.Case{
		{Name: "matching name is fine", Files: map[string]string{"user_store.go": "package p\n\ntype UserStore struct{}\n"}},
		{Name: "wrong name", Files: map[string]string{"store.go": "package p\n\ntype UserStore struct{}\n"}, Want: []string{"store.go:3"}},
		{Name: "two types", Files: map[string]string{"a.go": "package p\n\ntype A struct{}\ntype B struct{}\n"}, Want: []string{"a.go:4"}},
		{Name: "grouped types", Files: map[string]string{"a.go": "package p\n\ntype (\n\tA struct{}\n\tB struct{}\n)\n"}, Want: []string{"a.go:5"}},
		{Name: "acronym name", Files: map[string]string{"http_server.go": "package p\n\ntype HTTPServer struct{}\n"}},
		{Name: "entry file without a type", Files: map[string]string{"p.go": "package p\n\nfunc F() {}\n"}},
		{Name: "os suffix is a build constraint", Files: map[string]string{"event_darwin.go": "package p\n\ntype Event struct{}\n"}},
		{Name: "os and arch suffixes are build constraints", Files: map[string]string{"event_linux_amd64.go": "package p\n\ntype Event struct{}\n"}},
		{Name: "suffix that is no build constraint", Files: map[string]string{"event_mac.go": "package p\n\ntype Event struct{}\n"}, Want: []string{"event_mac.go:3"}},
		{Name: "test files are skipped", Files: map[string]string{"a_test.go": "package p\n\ntype A struct{}\ntype B struct{}\n"}},
	})
}
