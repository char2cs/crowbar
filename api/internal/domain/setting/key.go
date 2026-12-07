package setting

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const keySeparator = "."

type Key string

func ParseKey(
	raw string,
) (
	key Key,
	err error,
) {
	prefix, name, found := strings.Cut(raw, keySeparator)
	if !found || name == "" {
		return "", problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("setting key %q must be <prefix>%s<name>", raw, keySeparator),
		)
	}
	if _, err := domain.NewExtensionID(prefix); err != nil {
		return "", fmt.Errorf("setting key %q: prefix: %w", raw, err)
	}
	return Key(raw), nil
}

func (k Key) Prefix() string {
	prefix, _, _ := strings.Cut(string(k), keySeparator)
	return prefix
}

func (k Key) OwnedBy(
	id domain.ExtensionID,
) bool {
	return k.Prefix() == id.String()
}

func (k Key) String() string { return string(k) }
