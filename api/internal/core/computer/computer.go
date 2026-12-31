package computer

import (
	"context"
	"strings"
	"unicode"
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
		if name := shown(string(shared)); err == nil && name != "" {
			return name
		}
	}
	host, err := hostname()
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(shown(host), mDNSSuffix)
}

func shown(
	name string,
) string {
	return strings.TrimSpace(strings.Map(shownRune, name))
}

func shownRune(
	r rune,
) rune {
	if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
		return -1
	}
	return r
}
