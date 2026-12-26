package naming_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/naming"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestImportShadow(t *testing.T) {
	const imports = "import (\n\t\"net/url\"\n\t\"strings\"\n)\n\nvar _ = url.URL{}\nvar _ = strings.ToLower\n\n"
	ruletest.RunFileCases(t, naming.ImportShadow, []ruletest.Case{
		ruletest.Body("param", imports+"func f(url string) {}\n", ruletest.At(9)),
		ruletest.Body("named result", imports+"func f() (strings int) { return 0 }\n", ruletest.At(9)),
		ruletest.Body("receiver", imports+"func (url T) f() {}\n", ruletest.At(9)),
		ruletest.Body("func literal param", imports+"var _ = func(strings int) {}\n", ruletest.At(9)),
		ruletest.Body("var", imports+"func f() {\n\tvar url int\n\t_ = url\n}\n", ruletest.At(10)),
		ruletest.Body("short declaration", imports+"func f() {\n\tstrings := 1\n\t_ = strings\n}\n", ruletest.At(10)),
		ruletest.Body("range key", imports+"func f(items []int) {\n\tfor url := range items {\n\t\t_ = url\n\t}\n}\n", ruletest.At(10)),
		ruletest.Body("plain assignment is not a declaration", imports+"func f(count int) {\n\tcount = 1\n}\n"),
		ruletest.Body("different names", imports+"func f(address string, text string) {}\n"),
		ruletest.Body("no imports", "func f(url string) {}\n"),
		ruletest.Body("aliased import", "import str \"strings\"\n\nvar _ = str.ToLower\n\nfunc f(str int) {}\n", ruletest.At(5)),
		ruletest.Body("alias frees the package name", "import str \"strings\"\n\nvar _ = str.ToLower\n\nfunc f(strings int) {}\n"),
		ruletest.Body("versioned path", "import \"github.com/x/jsonschema/v6\"\n\nvar _ = jsonschema.X\n\nfunc f(jsonschema int) {}\n", ruletest.At(5)),
		ruletest.Body("blank import", "import _ \"embed\"\n\nfunc f(embed int) {}\n"),
	})
}
