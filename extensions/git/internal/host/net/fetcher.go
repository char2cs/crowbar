package net

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
)

type Fetcher interface {
	Fetch(req avatar.FetchRequest) (
		resp avatar.FetchResponse,
		err error,
	)
}
