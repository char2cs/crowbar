package witbind

import (
	"fmt"
	"go/format"
)

const genFormatFail = "format %s: %w"

func genAssemble(
	name string,
	pkg string,
	body string,
) (
	file GenFile,
	err error,
) {
	source := fmt.Sprintf("package %s\n\n%s\n%s", pkg, genImportBlock(body), body)
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return file, fmt.Errorf(genFormatFail, name, err)
	}
	return GenFile{Name: name, Content: formatted}, nil
}
