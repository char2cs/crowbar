package storm

import (
	"io/fs"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type Config struct {
	Binary   engine.Binary
	Tables   fs.FS
	Workdir  string
	Path     string
	Provider string
}
