package witbind

import (
	"fmt"
	"strings"
)

const (
	genWacogoPath = "github.com/partite-ai/wacogo"
	genHostPath   = "github.com/partite-ai/wacogo/host"
)

type genImport struct {
	Marker string
	Path   string
}

func genStandardImports() []genImport {
	return []genImport{
		{Marker: "context.", Path: "context"},
		{Marker: "errors.", Path: "errors"},
		{Marker: "fmt.", Path: "fmt"},
		{Marker: "math.", Path: "math"},
	}
}

func genModuleImports() []genImport {
	return []genImport{
		{Marker: "wacogo.", Path: genWacogoPath},
		{Marker: "host.", Path: genHostPath},
	}
}

func genImportBlock(body string) string {
	var builder strings.Builder
	builder.WriteString("import (\n")
	for _, group := range [][]genImport{genStandardImports(), genModuleImports()} {
		builder.WriteString(genImportGroup(group, body))
		builder.WriteString("\n")
	}
	builder.WriteString(")\n")
	return builder.String()
}

func genImportGroup(
	group []genImport,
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
