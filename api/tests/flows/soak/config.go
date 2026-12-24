package soak

import (
	"io/fs"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

type Config struct {
	Binary   daemon.Binary
	Tables   fs.FS
	Workdir  string
	Fixture  string
	Script   string
	Duration time.Duration
	Pace     time.Duration
}
