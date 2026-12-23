package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	pointerSeparator = "/"
	pointerTilde     = "~"
	pointerEscapedSl = "~1"
	pointerEscapedTl = "~0"
)

var ErrNoPointerTarget = errors.New("variant: capture pointer finds nothing")

func Capture(
	scope *Scope,
	pointers map[string]string,
	document []byte,
) error {
	if len(pointers) == 0 {
		return nil
	}
	root, err := Decode(document)
	if err != nil {
		return fmt.Errorf("capture: %w", err)
	}
	for name, pointer := range pointers {
		value, err := follow(root, pointer)
		if err != nil {
			return fmt.Errorf("capture %q: %w", name, err)
		}
		scope.Set(name, value)
	}
	return nil
}

func Decode(
	document []byte,
) (
	root any,
	err error,
) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	if err = decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("decode document: %w", err)
	}
	return root, nil
}

func follow(
	root any,
	pointer string,
) (
	value any,
	err error,
) {
	if pointer == pointerSeparator {
		return root, nil
	}
	value = root
	for _, token := range strings.Split(strings.TrimPrefix(pointer, pointerSeparator), pointerSeparator) {
		token = strings.ReplaceAll(strings.ReplaceAll(token, pointerEscapedSl, pointerSeparator), pointerEscapedTl, pointerTilde)
		var found bool
		if value, found = parseSegment(token).step(value); !found {
			return nil, fmt.Errorf("pointer %q at %q: %w", pointer, token, ErrNoPointerTarget)
		}
	}
	return value, nil
}

func Child(
	parent any,
	token string,
) (
	value any,
	found bool,
) {
	switch typed := parent.(type) {
	case map[string]any:
		value, found = typed[token]
		return value, found
	case []any:
		index, err := strconv.Atoi(token)
		if index < 0 {
			index += len(typed)
		}
		inRange := index >= 0 && index < len(typed)
		if err != nil || !inRange {
			return nil, false
		}
		return typed[index], true
	default:
		return nil, false
	}
}
