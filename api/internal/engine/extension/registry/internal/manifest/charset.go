package manifest

import (
	"strings"
	"unicode/utf8"
)

const (
	tokenJoiners     = ".-_"
	hostJoiners      = ".-"
	envNameJoiner    = '_'
	digestLength     = 64
	hexAlphabetStart = 'a'
	hexAlphabetEnd   = 'f'
)

func isLower(r rune) bool { return r >= 'a' && r <= 'z' }

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isHexLetter(r rune) bool { return r >= hexAlphabetStart && r <= hexAlphabetEnd }

func isLowerHex(r rune) bool { return isDigit(r) || isHexLetter(r) }

func isIdentifierRune(
	r rune,
	joiner rune,
) bool {
	return isLower(r) || isDigit(r) || r == joiner
}

func isIdentifier(
	value string,
	joiner rune,
) bool {
	first, _ := utf8.DecodeRuneInString(value)
	if !isLower(first) {
		return false
	}
	return !strings.ContainsFunc(value, func(r rune) bool {
		return !isIdentifierRune(r, joiner)
	})
}

func isTokenRune(r rune) bool {
	return isLower(r) || isUpper(r) || isDigit(r) || strings.ContainsRune(tokenJoiners, r)
}

func isToken(value string) bool {
	return value != "" && !strings.ContainsFunc(value, func(r rune) bool {
		return !isTokenRune(r)
	})
}

func isHostRune(r rune) bool {
	return isLower(r) || isDigit(r) || strings.ContainsRune(hostJoiners, r)
}

func isHost(value string) bool {
	edgeDot := strings.HasPrefix(value, ".") || strings.HasSuffix(value, ".")
	return value != "" && !edgeDot && !strings.ContainsFunc(value, func(r rune) bool {
		return !isHostRune(r)
	})
}

func isEnvRune(r rune) bool {
	return isUpper(r) || isLower(r) || isDigit(r) || r == envNameJoiner
}

func isEnvName(value string) bool {
	first, _ := utf8.DecodeRuneInString(value)
	if isDigit(first) {
		return false
	}
	return value != "" && !strings.ContainsFunc(value, func(r rune) bool {
		return !isEnvRune(r)
	})
}

func isDigits(value string) bool {
	return value != "" && !strings.ContainsFunc(value, func(r rune) bool {
		return !isDigit(r)
	})
}

func isDigest(value string) bool {
	return len(value) == digestLength && !strings.ContainsFunc(value, func(r rune) bool {
		return !isLowerHex(r)
	})
}
