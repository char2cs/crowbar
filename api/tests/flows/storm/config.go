package storm

import (
	"io/fs"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

type Config struct {
	Binary   daemon.Binary
	Tables   fs.FS
	Workdir  string
	Path     string
	Provider string
}
