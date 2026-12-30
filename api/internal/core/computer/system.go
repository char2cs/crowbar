package computer

import (
	"context"
	"os"
	"os/exec"
	"runtime"
)

const (
	sharingTool    = "/usr/sbin/scutil"
	sharingSetting = "ComputerName"
)

func System(
	ctx context.Context,
) string {
	return Name(ctx, runtime.GOOS, sharingName, os.Hostname)
}

func sharingName(
	ctx context.Context,
) (
	name []byte,
	err error,
) {
	return exec.CommandContext(ctx, sharingTool, "--get", sharingSetting).Output()
}
