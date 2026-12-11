package mcp

import "context"

type CoreTitles interface {
	Rename(
		ctx context.Context,
		id string,
		title string,
		source string,
	) error
}
