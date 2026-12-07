package client

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	pairCommand    = "pair"
	pairCodePrefix = "Pairing code"
	lineBreak      = "\n"
)

var (
	ErrPairFailed = errors.New("client: crowbar pair exited non-zero")
	ErrNoCode     = errors.New("client: crowbar pair printed no pairing code")
)

func MintCode(
	ctx context.Context,
	cli CLI,
) (
	code string,
	err error,
) {
	result, err := cli.Run(ctx, "", pairCommand)
	if err != nil {
		return "", fmt.Errorf("mint code: %w", err)
	}
	if result.Exit != 0 {
		return "", fmt.Errorf("mint code: exit %d: %s: %w", result.Exit, result.Stderr, ErrPairFailed)
	}
	for line := range strings.SplitSeq(result.Stdout, lineBreak) {
		if value, found := strings.CutPrefix(line, pairCodePrefix); found && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value), nil
		}
	}
	return "", fmt.Errorf("mint code: %w", ErrNoCode)
}
