package assemble

import (
	"fmt"
	"go/format"
)

const genFormatFail = "format %s: %w"

func Assemble(
	name string,
	pkg string,
	body string,
	imports Imports,
) (
	file File,
	err error,
) {
	source := fmt.Sprintf("package %s\n\n%s\n%s", pkg, genImportBlock(body, imports), body)
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return file, fmt.Errorf(genFormatFail, name, err)
	}
	return newGenFile(name, formatted), nil
}
