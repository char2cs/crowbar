package gen

import (
	"fmt"
	"go/format"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
)

const genFormatFail = "format %s: %w"

func genAssemble(
	name string,
	pkg string,
	body string,
) (
	file spec.File,
	err error,
) {
	source := fmt.Sprintf("package %s\n\n%s\n%s", pkg, write.ImportBlock(body), body)
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return file, fmt.Errorf(genFormatFail, name, err)
	}
	return spec.NewFile(name, formatted), nil
}
