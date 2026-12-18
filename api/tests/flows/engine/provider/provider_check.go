package provider

import (
	"context"
	"path/filepath"
)

func VerifyProviders(
	ctx context.Context,
	tag string,
	fakes string,
) error {
	if fakes == "" {
		return nil
	}
	allowed, err := filepath.EvalSymlinks(fakes)
	if err != nil {
		allowed = filepath.Clean(fakes)
	}
	escaped := escapedProviders(ctx, tag, allowed)
	if len(escaped) == 0 {
		return nil
	}
	return &ProviderEscapeError{Members: escaped}
}
