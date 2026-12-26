package seed

import (
	"context"
	"fmt"
)

func Seed(
	ctx context.Context,
	installer Installer,
	enroller Enroller,
	pkg []byte,
) error {
	if len(pkg) == 0 {
		return nil
	}
	unpacked, err := installer.Install(ctx, pkg)
	if err != nil {
		return fmt.Errorf("bundled: install: %w", err)
	}
	if err = enroller.Enroll(ctx, unpacked); err != nil {
		return fmt.Errorf("%w %s: %w", ErrEnroll, unpacked.ID, err)
	}
	return nil
}
