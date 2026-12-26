package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	browserpointer "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser/pointer"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

const browserResolveOp = "resolve"

func (b *tools) resolve(
	ctx context.Context,
	threadID string,
	args json.RawMessage,
) (
	text string,
	err error,
) {
	var input struct {
		Pointer string `json:"pointer"`
		Detail  string `json:"detail"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(args)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&input); err != nil {
		return "", fmt.Errorf("mcp: browser_resolve: arguments are not valid: %w", err)
	}
	if input.Detail == "" {
		input.Detail = browserpointer.DetailRefs
	}
	details := []string{browserpointer.DetailRefs, browserpointer.DetailText, browserpointer.DetailHTML, browserpointer.DetailStyles}
	if !slices.Contains(details, input.Detail) {
		return "", fmt.Errorf("mcp: browser_resolve: detail must be one of %s", strings.Join(details, ", "))
	}
	pointers, err := browserpointer.Parse(input.Pointer)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(pointers))
	for i, pointer := range pointers {
		resolved, err := b.resolvePointer(ctx, threadID, pointer, input.Detail)
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("pointer %d: %s", i+1, resolved))
	}
	return strings.Join(parts, "\n\n"), nil
}

func (b *tools) resolvePointer(
	ctx context.Context,
	threadID string,
	pointer browserpointer.Pointer,
	detail string,
) (
	text string,
	err error,
) {
	head := pointer.Summary()
	forwarded, err := json.Marshal(map[string]any{"items": pointer.Items, "detail": detail})
	if err != nil {
		return "", fmt.Errorf("mcp: browser_resolve: %w", err)
	}
	raw, err := b.access.Do(ctx, threadID, browserResolveOp, pointer.Tab, forwarded)
	if errors.Is(err, workbench.ErrUnknownTab) {
		return fmt.Sprintf("%s\n%s\nit pointed at: %s", head, workbench.ErrUnknownTab.Error(), pointer.ItemLabels()), nil
	}
	if err != nil {
		return "", fmt.Errorf("mcp: browser_resolve: %w", err)
	}
	var answer struct {
		Items []browserpointer.ResolvedItem `json:"items"`
	}
	if err = json.Unmarshal(raw, &answer); err != nil {
		return "", fmt.Errorf("mcp: browser_resolve: the desktop app returned an unreadable answer: %w", err)
	}
	current, found := browserTabURL(b.access.Tabs(threadID), pointer.Tab)
	if found && current != pointer.URL {
		head += fmt.Sprintf("\nnote: the tab has navigated since the pick; now at %s", current)
	}
	return head + "\n" + renderBrowserResolved(pointer, answer.Items, detail), nil
}

func renderBrowserResolved(
	pointer browserpointer.Pointer,
	got []browserpointer.ResolvedItem,
	detail string,
) (
	text string,
) {
	lines := make([]string, 0, len(pointer.Items)+1)
	for i, raw := range pointer.Items {
		label := browserpointer.DecodeItem(raw).Label()
		lines = append(lines, fmt.Sprintf("%d %s: %s", i+1, label, browserItemOutcome(got, i, detail)))
	}
	if pointer.More > 0 {
		lines = append(lines, fmt.Sprintf("(+%d more items were picked but not included)", pointer.More))
	}
	return strings.Join(lines, "\n")
}

func browserItemOutcome(
	got []browserpointer.ResolvedItem,
	index int,
	detail string,
) (
	outcome string,
) {
	if index >= len(got) {
		return "no answer"
	}
	if !got[index].Found {
		return "gone"
	}
	return got[index].Describe(detail)
}
