package crowbar

import "time"

const (
	fakeSocketName = "crowbar.sock"
	BadPackage     = "bad.crowbar-ext"
	BadCode        = 10
	TestWindow     = 20 * time.Second
	HomeEnvName    = "CROWBAR_HOME"
	fakeServeArg   = "serve"
	fakeExtArg     = "ext"
	FlagExtension  = "extension"
	flagCrowbar    = "crowbar"
	FlagSubject    = "subject"

	packageTestPattern = "^TestPackage$"
	scriptMode         = 0o700
)
