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
)

const statusKey = "status"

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
	var data map[string]any
	if err := response.Data(&data); err != nil {
		return fmt.Errorf("expect response: %w", err)
	}
	return expectFields(data, wanted)
}

func expectFields(
	data map[string]any,
	wanted map[string]any,
) error {
	for _, key := range slices.Sorted(maps.Keys(wanted)) {
		if !sameValue(data[key], wanted[key]) {
			return fmt.Errorf("expect field %q: got %v, want %v: %w", key, data[key], wanted[key], ErrUnexpected)
		}
	}
	return nil
}

func expectCommand(
	result client.CLIResult,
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
