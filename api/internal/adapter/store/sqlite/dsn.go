package sqlite

import (
	"net/url"
	"os"
	"strings"
)

const (
	synchronousPragma = "_pragma=synchronous(NORMAL)"
	immutableQuery    = "immutable=1"
	readOnlyQuery     = "mode=ro"
	walSuffix         = "-wal"
)

func DSN(
	path string,
) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + synchronousPragma
}

func ReadOnlyDSN(
	path string,
) string {
	query := immutableQuery
	if wal, err := os.Stat(path + walSuffix); err == nil && wal.Size() > 0 {
		query = readOnlyQuery
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: query}).String()
}
