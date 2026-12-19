package listing

import (
	"fmt"
	"strconv"
)

const PageSize = 50

func Page(
	tools []Tool,
	cursor string,
) (
	result Result,
	err error,
) {
	start, err := cursorOffset(cursor, len(tools))
	if err != nil {
		return Result{}, err
	}
	end := min(start+PageSize, len(tools))
	result = Result{Tools: append([]Tool{}, tools[start:end]...)}
	if end < len(tools) {
		result.NextCursor = strconv.Itoa(end)
	}
	return result, nil
}

func cursorOffset(
	cursor string,
	total int,
) (
	offset int,
	err error,
) {
	if cursor == "" {
		return 0, nil
	}
	offset, err = strconv.Atoi(cursor)
	outOfRange := offset < 0 || offset > total
	if err != nil || outOfRange {
		return 0, fmt.Errorf("mcp: invalid cursor %q", cursor)
	}
	return offset, nil
}
