package computer

import (
	"context"
	"strings"
)

const (
	macOS      = "darwin"
	mDNSSuffix = ".local"
)

func Name(
	ctx context.Context,
	goos string,
	sharingName func(context.Context) ([]byte, error),
	hostname func() (string, error),
) string {
	if goos == macOS {
		shared, err := sharingName(ctx)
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
