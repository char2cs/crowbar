package write

import (
	"fmt"
	"strings"
)

const (
	genWacogoPath = "github.com/partite-ai/wacogo"
	genHostPath   = "github.com/partite-ai/wacogo/host"
)

func genStandardImports() []candidate {
	return []candidate{
		{Marker: "context.", Path: "context"},
		{Marker: "errors.", Path: "errors"},
		{Marker: "fmt.", Path: "fmt"},
		{Marker: "math.", Path: "math"},
	}
}

func genModuleImports() []candidate {
	return []candidate{
		{Marker: "wacogo.", Path: genWacogoPath},
		{Marker: "host.", Path: genHostPath},
	}
}

func ImportBlock(body string) string {
	var builder strings.Builder
	builder.WriteString("import (\n")
	for _, group := range [][]candidate{genStandardImports(), genModuleImports()} {
		builder.WriteString(genImportGroup(group, body))
		builder.WriteString("\n")
	}
	builder.WriteString(")\n")
	return builder.String()
}

func genImportGroup(
	group []candidate,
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
