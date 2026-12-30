package offer

import (
	"net"
	"net/netip"
	"net/url"
	"slices"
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
	phoneTakes    = 16
	labelHyphen   = "-"
	labelLetters  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"
)

func phoneAddresses(
	addresses []string,
) (
	named []string,
) {
	named = slices.DeleteFunc(slices.Clone(addresses), unreadable)
	if len(named) <= phoneTakes {
		return named
	}
	return append(named[:phoneTakes-1], named[len(named)-1])
}

func unreadable(
	address string,
) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return true
	}
	if ip, parseErr := netip.ParseAddr(host); parseErr == nil {
		return ip.Zone() != ""
	}
	return slices.ContainsFunc(strings.Split(host, "."), unreadableLabel)
}

func unreadableLabel(
	label string,
) bool {
	strange := label == "" || strings.Trim(label, labelLetters) != ""
	hyphened := strings.HasPrefix(label, labelHyphen) || strings.HasSuffix(label, labelHyphen)
	return strange || hyphened
}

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
