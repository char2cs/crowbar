package scenario

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownSurface = errors.New("scenario: unknown surface")

type Surface string

const (
	SurfaceAPI   Surface = "api"
	SurfaceCLI   Surface = "cli"
	SurfaceShell Surface = "shell"
	SurfacePane  Surface = "pane"
)

func surfaces() []Surface {
	return []Surface{SurfaceAPI, SurfaceCLI, SurfaceShell, SurfacePane}
}

func (s Surface) Validate() error {
	if slices.Contains(surfaces(), s) {
		return nil
	}
	return fmt.Errorf("validate surface: %q: %w", string(s), ErrUnknownSurface)
}
