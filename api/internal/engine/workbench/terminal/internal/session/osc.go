package session

import (
	"bytes"
	"net/url"
	"strings"
)

const (
	osc7Prefix = "\x1b]7;"
	fileScheme = "file://"
	belByte    = '\x07'
	escByte    = '\x1b'
	stringEnd  = '\\'
)

func parseLastOSC7(b []byte) (
	last string,
	found bool,
) {
	for {
		start := bytes.Index(b, []byte(osc7Prefix))
		if start < 0 {
			return last, found
		}
		b = b[start+len(osc7Prefix):]
		end := oscTerminator(b)
		if end < 0 {
			return last, found
		}
		path, ok := filePath(string(b[:end]))
		b = b[end+1:]
		if ok {
			last, found = path, true
		}
	}
}

func oscTerminator(
	b []byte,
) int {
	for i := range b {
		if b[i] == belByte || isStringTerminator(b, i) {
			return i
		}
	}
	return -1
}

func isStringTerminator(
	b []byte,
	i int,
) bool {
	return b[i] == escByte && i+1 < len(b) && b[i+1] == stringEnd
}

func filePath(
	uri string,
) (
	string,
	bool,
) {
	if !strings.HasPrefix(uri, fileScheme) {
		return "", false
	}
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Path == "" {
		return "", false
	}
	return parsed.Path, true
}
