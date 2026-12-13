package real

import (
	"io"
)

const (
	ExitReady  = 0
	ExitNotRun = 3
)

func Report(
	out io.Writer,
	home string,
	providers []Provider,
) (
	code int,
) {
	missing := Missing(home, providers)
	for _, name := range missing {
		if _, err := io.WriteString(out, "not-run: "+name+" credentials absent\n"); err != nil {
			return ExitNotRun
		}
	}
	if len(missing) > 0 {
		return ExitNotRun
	}
	return ExitReady
}
