package crowbar

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func runExt(
	args []string,
) int {
	installsBad := len(args) > 1 && args[0] == "install" && strings.HasSuffix(args[1], BadPackage)
	if installsBad {
		fmt.Fprintln(os.Stderr, "bad package")
		return BadCode
	}
	out := map[string]any{"id": "sample", "version": "1.0.0", "state": "installed"}
	if args[0] == "list" {
		return emit([]any{out})
	}
	return emit(out)
}

func emit(
	value any,
) int {
	if json.NewEncoder(os.Stdout).Encode(value) != nil {
		return 1
	}
	return 0
}
