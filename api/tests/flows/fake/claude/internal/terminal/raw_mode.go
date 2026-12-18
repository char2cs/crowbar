package terminal

import (
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/x/term"
)

func EnterRawMode(
	source io.Reader,
) error {
	file, isFile := source.(*os.File)
	if !isFile || !term.IsTerminal(file.Fd()) {
		return nil
	}
	if _, err := term.MakeRaw(file.Fd()); err != nil {
		return fmt.Errorf("enter raw mode: %w", err)
	}
	return nil
}
