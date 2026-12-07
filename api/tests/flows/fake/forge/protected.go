package main

import "strings"

const defaultProtected = "main"

func protectedOrDefault(
	branches []string,
) string {
	if branches == nil {
		return defaultProtected
	}
	return strings.Join(branches, "\n")
}
