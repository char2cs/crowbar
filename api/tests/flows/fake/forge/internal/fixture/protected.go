package fixture

import "strings"

const defaultProtected = "main"

func ProtectedOrDefault(
	branches []string,
) string {
	if branches == nil {
		return defaultProtected
	}
	return strings.Join(branches, "\n")
}
