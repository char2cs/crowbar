package computer

import (
	"context"
	"strings"
)

const linux = "linux"

func LocalName(
	ctx context.Context,
	goos string,
	macName func(context.Context) ([]byte, error),
	avahiName func(context.Context) (string, error),
) string {
	switch goos {
	case macOS:
		return macLocalName(ctx, macName)
	case linux:
		return announcedName(ctx, avahiName)
	}
	return ""
}

func macLocalName(
	ctx context.Context,
	macName func(context.Context) ([]byte, error),
) string {
	said, err := macName(ctx)
	host := strings.TrimSpace(string(said))
	if err != nil || host == "" {
		return ""
	}
	return host + mDNSSuffix
}

func announcedName(
	ctx context.Context,
	avahiName func(context.Context) (string, error),
) string {
	name, err := avahiName(ctx)
	if err != nil || !strings.HasSuffix(name, mDNSSuffix) {
		return ""
	}
	return name
}
