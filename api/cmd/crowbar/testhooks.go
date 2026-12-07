//go:build testhooks

package main

import (
	"fmt"
	"io"
)

const readyLineFormat = "crowbar: ready address=%s\n"

func announceReady(
	w io.Writer,
	address string,
) error {
	announced, err := interpose(address)
	if err != nil {
		return fmt.Errorf("announce ready: %w", err)
	}
	if _, err = fmt.Fprintf(w, readyLineFormat, announced); err != nil {
		return fmt.Errorf("announce ready: %w", err)
	}
	return nil
}
