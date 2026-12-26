package assemble

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

const (
	genWacogoPath = "github.com/partite-ai/wacogo"
	genHostPath   = "github.com/partite-ai/wacogo/host"
)

type Imports struct {
	Base     string
	Siblings []string
}

func genStandardImports() []importMarker {
	return []importMarker{
		{Marker: "context.", Path: "context"},
		{Marker: "errors.", Path: "errors"},
		{Marker: "fmt.", Path: "fmt"},
		{Marker: "math.", Path: "math"},
	}
}

func genModuleImports() []importMarker {
	return []importMarker{
		{Marker: "wacogo.", Path: genWacogoPath},
		{Marker: "host.", Path: genHostPath},
	}
}

func genImportBlock(
	body string,
	imports Imports,
) string {
	var builder strings.Builder
	builder.WriteString("import (\n")
	for _, group := range [][]importMarker{genStandardImports(), genModuleImports(), genSiblingImports(body, imports)} {
		builder.WriteString(genImportGroup(group, body))
		builder.WriteString("\n")
	}
	builder.WriteString(")\n")
	return builder.String()
}

func genSiblingImports(
	body string,
	imports Imports,
) (siblings []importMarker) {
	for _, relative := range imports.Siblings {
		name := path.Base(relative)
		pattern := regexp.MustCompile(`(^|[^\w.])` + regexp.QuoteMeta(name) + `\.[A-Z]`)
		if pattern.MatchString(body) {
			siblings = append(siblings, importMarker{Marker: name + ".", Path: imports.Base + "/" + relative})
		}
	}
	return siblings
}

func genImportGroup(
	group []importMarker,
	body string,
) string {
	var builder strings.Builder
	for _, candidate := range group {
		if strings.Contains(body, candidate.Marker) {
			fmt.Fprintf(&builder, "\t%q\n", candidate.Path)
		}
	}
	return builder.String()
}
