package variant

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
)

const (
	statusKey = "status"
	notKey    = "not"
)

var ErrUnexpected = errors.New("variant: observed result differs from the scenario")

func expectResponse(
	response client.Response,
	expect map[string]any,
) error {
	wanted := maps.Clone(expect)
	status, named := wanted[statusKey]
	delete(wanted, statusKey)
	unsuccessful := response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices
	if !named && unsuccessful {
		return fmt.Errorf("expect response: status %d: %w", response.Status, ErrUnexpected)
	}
	if named && !sameValue(response.Status, status) {
		return fmt.Errorf("expect response: status %d, want %v: %w", response.Status, status, ErrUnexpected)
	}
	if len(wanted) == 0 {
		return nil
	}
	data, err := responseData(response)
	if err != nil {
		return fmt.Errorf("expect response: %w", err)
	}
	return expectFields(data, wanted)
}

func expectContains(
	response client.Response,
	contains map[string]any,
) error {
	if len(contains) == 0 {
		return nil
	}
	data, err := responseData(response)
	if err != nil {
		return fmt.Errorf("expect contains: %w", err)
	}
	for _, key := range slices.Sorted(maps.Keys(contains)) {
		got := lookup(data, key)
		if !includes(got, contains[key]) {
			return fmt.Errorf("expect contains %q: got %v, want %v: %w", key, got, contains[key], ErrUnexpected)
		}
	}
	return nil
}

func expectOrdered(
	response client.Response,
	ordered map[string]any,
) error {
	if len(ordered) == 0 {
		return nil
	}
	data, err := responseData(response)
	if err != nil {
		return fmt.Errorf("expect ordered: %w", err)
	}
	for _, key := range slices.Sorted(maps.Keys(ordered)) {
		got := lookup(data, key)
		if !includesInOrder(got, ordered[key]) {
			return fmt.Errorf("expect ordered %q: got %v, want %v in this order: %w", key, got, ordered[key], ErrUnexpected)
		}
	}
	return nil
}

func includesInOrder(
	got any,
	want any,
) bool {
	gotList, isList := got.([]any)
	wantList, wanted := want.([]any)
	if !isList || !wanted {
		return false
	}
	next := 0
	for _, item := range gotList {
		if next < len(wantList) && includes(item, wantList[next]) {
			next++
		}
	}
	return next == len(wantList)
}

func responseData(
	response client.Response,
) (
	data any,
	err error,
) {
	var payload json.RawMessage
	if response.Status >= http.StatusMultipleChoices {
		return decode(response.Body)
	}
	if err = response.Data(&payload); err != nil {
		return nil, err
	}
	return decode(payload)
}

func expectFields(
	data any,
	wanted map[string]any,
) error {
	for _, key := range slices.Sorted(maps.Keys(wanted)) {
		got := lookup(data, key)
		if !matches(got, wanted[key]) {
			return fmt.Errorf("expect field %q: got %v, want %v: %w", key, got, wanted[key], ErrUnexpected)
		}
	}
	return nil
}

func matches(
	got any,
	want any,
) bool {
	object, isObject := want.(map[string]any)
	if !isObject || len(object) != 1 {
		return sameValue(got, want)
	}
	unwanted, negated := object[notKey]
	if !negated {
		return sameValue(got, want)
	}
	return !sameValue(got, unwanted)
}

func lookup(
	data any,
	key string,
) any {
	if !strings.HasPrefix(key, pointerSeparator) {
		value, _ := child(data, key)
		return value
	}
	value, err := follow(data, key)
	if err != nil {
		return nil
	}
	return value
}

func includes(
	got any,
	want any,
) bool {
	switch wanted := want.(type) {
	case map[string]any:
		gotObject, isObject := got.(map[string]any)
		return isObject && includesEntries(gotObject, wanted)
	case []any:
		gotList, isList := got.([]any)
		return isList && includesElements(gotList, wanted)
	default:
		return sameValue(got, want)
	}
}

func includesEntries(
	got map[string]any,
	wanted map[string]any,
) bool {
	for key, want := range wanted {
		value, found := got[key]
		if !found || !includes(value, want) {
			return false
		}
	}
	return true
}

func includesElements(
	got []any,
	wanted []any,
) bool {
	return !slices.ContainsFunc(wanted, func(want any) bool { return !includedIn(got, want) })
}

func includedIn(
	got []any,
	want any,
) bool {
	return slices.ContainsFunc(got, func(item any) bool { return includes(item, want) })
}

func expectCommand(
	result cli.CLIResult,
	exit int,
	stdout string,
	stderr string,
) error {
	if result.Exit != exit {
		return fmt.Errorf("expect command: exit %d, want %d: %s: %w", result.Exit, exit, result.Stderr, ErrUnexpected)
	}
	if !strings.Contains(result.Stdout, stdout) {
		return fmt.Errorf("expect command: stdout %q lacks %q: %w", result.Stdout, stdout, ErrUnexpected)
	}
	if !strings.Contains(result.Stderr, stderr) {
		return fmt.Errorf("expect command: stderr %q lacks %q: %w", result.Stderr, stderr, ErrUnexpected)
	}
	return nil
}

func sameValue(
	got any,
	want any,
) bool {
	gotJSON, gotErr := json.Marshal(got)
	wantJSON, wantErr := json.Marshal(want)
	return gotErr == nil && wantErr == nil && bytes.Equal(gotJSON, wantJSON)
}
