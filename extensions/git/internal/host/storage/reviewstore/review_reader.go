package reviewstore

import (
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

type ReviewReader interface {
	Get(key string) (entry record.Entry, found bool, err error)
	List(prefix string) (keys []string, err error)
}
