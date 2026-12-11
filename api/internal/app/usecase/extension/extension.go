package extension

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "extension package path must be absolute")

func New(
	installer Installer,
	switcher Switcher,
	records Records,
	source Source,
) (
	installs Installs,
	power Power,
	reads Reader,
) {
	held := &usecase{installer: installer, switcher: switcher, records: records}
	return held, held, sourceReads{source: source}
}
