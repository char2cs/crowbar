package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

const (
	tokenSpaceRoot = "{space.root}"
	tokenSpaceID   = "{space.id}"
	tokenThreadID  = "{thread.id}"
	tokenFolderID  = "{folder.id}"
	tokenFolderTid = "{folder.thread}"
	tokenFootered  = "{footer.folder}"
)

var ErrUnknownToken = errors.New("extkit: unknown seed token")

func resolveSeed(
	seed session.Action,
	bound map[string]string,
) (
	resolved session.Action,
	err error,
) {
	values, err := substituteTokens(string(seed.Values), bound)
	if err != nil {
		return session.Action{}, fmt.Errorf("values of %s: %w", seed.ID, err)
	}
	if len(seed.Values) > 0 {
		seed.Values = json.RawMessage(values)
	}
	if seed.ThreadID, err = substituteTokens(seed.ThreadID, bound); err != nil {
		return session.Action{}, fmt.Errorf("thread of %s: %w", seed.ID, err)
	}
	if seed.FolderID, err = substituteTokens(seed.FolderID, bound); err != nil {
		return session.Action{}, fmt.Errorf("folder of %s: %w", seed.ID, err)
	}
	return seed, nil
}

func substituteTokens(
	text string,
	bound map[string]string,
) (
	resolved string,
	err error,
) {
	var pairs []string
	for _, token := range placeholderTokens(text) {
		value, known := bound[token]
		if !known {
			return "", fmt.Errorf("token %s: %w", token, ErrUnknownToken)
		}
		quoted, marshalErr := json.Marshal(value)
		if marshalErr != nil {
			return "", fmt.Errorf("token %s: %w", token, marshalErr)
		}
		pairs = append(pairs, token, strings.Trim(string(quoted), `"`))
	}
	return strings.NewReplacer(pairs...).Replace(text), nil
}

func placeholderTokens(
	text string,
) (
	tokens []string,
) {
	for start := strings.IndexByte(text, '{'); start >= 0; start = strings.IndexByte(text, '{') {
		text = text[start:]
		end := strings.IndexByte(text, '}')
		if end < 0 {
			return tokens
		}
		if isPlaceholder(text[1:end]) {
			tokens = append(tokens, text[:end+1])
		}
		text = text[1:]
	}
	return tokens
}

func isPlaceholder(
	inner string,
) (
	ok bool,
) {
	head, tail, found := strings.Cut(inner, ".")
	return found && isLowerWord(head) && isLowerWord(tail)
}

func isLowerWord(
	word string,
) (
	ok bool,
) {
	return word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyz") == ""
}

func ResolveCall(
	action session.Action,
	call session.Action,
	bound map[string]string,
) (
	resolved session.Action,
	err error,
) {
	if call, err = resolveSeed(call, bound); err != nil {
		return session.Action{}, fmt.Errorf("call %s: %w", action.ID, err)
	}
	if len(call.Values) > 0 {
		action.Values = call.Values
	}
	if call.FolderID != "" {
		action.FolderID = call.FolderID
	}
	if call.ThreadID != "" {
		action.ThreadID = call.ThreadID
	}
	return action, nil
}
