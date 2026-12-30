package offer

import (
	"net/url"
	"strings"
)

const (
	linkStart     = "crowbar://pair?"
	addressKey    = "a"
	codeKey       = "c"
	digestKey     = "f"
	nameKey       = "n"
	fixedKeys     = 3
	encodedSpace  = "%20"
	encodedColon  = "%3A"
	querySpace    = "+"
	readableColon = ":"
)

func pairingLink(
	name string,
	code string,
	digest string,
	addresses []string,
) string {
	parts := make([]string, 0, len(addresses)+fixedKeys)
	for _, address := range addresses {
		parts = append(parts, pair(addressKey, address))
	}
	parts = append(parts, pair(codeKey, code), pair(digestKey, digest), pair(nameKey, name))
	return linkStart + strings.Join(parts, "&")
}

func pair(
	key string,
	value string,
) string {
	readable := strings.NewReplacer(querySpace, encodedSpace, encodedColon, readableColon)
	return key + "=" + readable.Replace(url.QueryEscape(value))
}
