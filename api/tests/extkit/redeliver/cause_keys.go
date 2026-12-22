package redeliver

import "github.com/google/uuid"

type causeKeys struct {
	thread  string
	folder  string
	request string
	file    string
	target  string
}

func newCauseKeys(
	target string,
) *causeKeys {
	return &causeKeys{
		target:  target,
		thread:  uuid.NewString(),
		folder:  uuid.NewString(),
		request: uuid.NewString(),
		file:    uuid.NewString(),
	}
}
