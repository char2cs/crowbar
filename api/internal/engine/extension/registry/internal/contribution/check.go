package contribution

import (
	"slices"
	"strings"
)

const (
	keyContrib     = "contributes"
	reasonRequired = "is required"
	reasonOneOf    = "must be one of %s"
	reasonDup      = "%q is declared twice"
	reasonToken    = "must be letters, digits, dot, dash or underscore"
	reasonUnknown  = "refers to %q, which is not declared"
)

func Check(set Set) error {
	checks := []func(Set) error{
		checkDeclared,
		checkFolders,
		checkActions,
		checkCommands,
		checkPages,
		checkModals,
		checkReferences,
	}
	for _, check := range checks {
		if err := check(set); err != nil {
			return err
		}
	}
	return nil
}

func requireFields(fields ...field) error {
	for _, item := range fields {
		if strings.TrimSpace(item.value) == "" {
			return reject(item.key, reasonRequired)
		}
	}
	return nil
}

func requireOneOf(
	key string,
	value string,
	allowed ...string,
) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	return rejectf(key, reasonOneOf, strings.Join(allowed, " | "))
}

func requireToken(
	key string,
	value string,
) error {
	if value != "" && !strings.ContainsFunc(value, isOutsideToken) {
		return nil
	}
	return reject(key, reasonToken)
}

func isOutsideToken(r rune) bool {
	letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	digit := r >= '0' && r <= '9'
	return !letter && !digit && !strings.ContainsRune(".-_", r)
}

func rejectDuplicate(
	key string,
	values []string,
) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, repeated := seen[value]; repeated {
			return rejectf(key, reasonDup, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}

func requireDeclared(
	key string,
	value string,
	declared []string,
) error {
	if value == "" || slices.Contains(declared, value) {
		return nil
	}
	return rejectf(key, reasonUnknown, value)
}

func declaredIDs(set Set) (ids []string) {
	ids = make([]string, 0, len(set.Actions)+len(set.Handlers)+len(set.Commands))
	for _, action := range set.Actions {
		ids = append(ids, action.ID)
	}
	ids = append(ids, set.Handlers...)
	for _, command := range set.Commands {
		ids = append(ids, command.ID)
	}
	return ids
}
