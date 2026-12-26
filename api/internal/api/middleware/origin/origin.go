package origin

import (
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
)

const (
	EnvAllowedOrigins = "CROWBAR_ALLOWED_ORIGINS"

	tauriScheme     = "tauri"
	localhostName   = "localhost"
	localhostSuffix = ".localhost"
	listSeparator   = ","
)

func Allowed(
	origin string,
	requestHost string,
) bool {
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || isHostless(u) {
		return false
	}
	return u.Scheme == tauriScheme ||
		isLocal(u.Hostname()) ||
		isSameHost(u, requestHost) ||
		slices.Contains(parseList(os.Getenv(EnvAllowedOrigins)), origin)
}

func isHostless(
	u *url.URL,
) bool {
	return u.Host == "" && u.Scheme == ""
}

func isSameHost(
	u *url.URL,
	requestHost string,
) bool {
	return requestHost != "" && u.Host == requestHost
}

func isLocal(
	host string,
) bool {
	named := host == localhostName || strings.HasSuffix(host, localhostSuffix)
	return named || isLoopbackIP(host)
}

func isLoopbackIP(
	host string,
) bool {
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

func parseList(
	raw string,
) (out []string) {
	for p := range strings.SplitSeq(raw, listSeparator) {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
