package soak

import (
	"io/fs"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type Config struct {
	Binary   engine.Binary
	Tables   fs.FS
	Workdir  string
	Fixture  string
	Script   string
	Duration time.Duration
}
