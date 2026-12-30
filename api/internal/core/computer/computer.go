package computer

import (
	"context"
	"strings"
)

const (
	macOS          = "darwin"
	mDNSSuffix     = ".local"
	sharingTool    = "/usr/sbin/scutil"
	sharingGet     = "--get"
	sharingSetting = "ComputerName"
)

func Name(
	ctx context.Context,
	goos string,
	run func(context.Context, ...string) ([]byte, error),
	hostname func() (string, error),
) string {
	if goos == macOS {
		shared, err := run(ctx, sharingTool, sharingGet, sharingSetting)
		if name := strings.TrimSpace(string(shared)); err == nil && name != "" {
			return name
		}
	}
	host, err := hostname()
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(host, mDNSSuffix)
}
