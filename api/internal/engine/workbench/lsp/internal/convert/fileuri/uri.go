package fileuri

import (
	"strings"
)

const fileURIScheme = "file://"

func PathFromURI(
	uri string,
) string {
	return strings.TrimPrefix(uri, fileURIScheme)
}

func URIFromPath(
	path string,
) string {
	return fileURIScheme + path
}
