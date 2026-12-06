package main

import "github.com/google/uuid"

const identityWidth = 16

func identify(
	prefix string,
) string {
	return prefix + uuid.NewString()[:identityWidth]
}
