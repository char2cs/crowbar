package crowbar

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	fakeSocketName = "crowbar.sock"
	BadPackage     = "bad.crowbar-ext"
	LaterAction    = "later"
	BadCode        = 10
	TestWindow     = 20 * time.Second
	HomeEnvName    = home.EnvVar
	fakeServeArg   = "serve"
	fakeExtArg     = "ext"
	FlagExtension  = "extension"
	flagCrowbar    = "crowbar"
	FlagSubject    = "subject"

	packageTestPattern = "^TestPackage$"
	scriptMode         = 0o700
)
