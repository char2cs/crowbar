package engine

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	crowbarDirName     = ".crowbar"
	descriptorsDirName = "descriptors"
	descriptorFileMode = 0o600
)

func InstallDescriptors(
	home Home,
	sources []string,
) (
	err error,
) {
	if len(sources) == 0 {
		return nil
	}
	dir := filepath.Join(home.Root, crowbarDirName, descriptorsDirName)
	if err = os.MkdirAll(dir, dirMode); err != nil {
		return fmt.Errorf("install descriptors: create %s: %w", dir, err)
	}
	for _, source := range sources {
		data, readErr := os.ReadFile(filepath.Clean(source))
		if readErr != nil {
			return fmt.Errorf("install descriptors: read %s: %w", source, readErr)
		}
		target := filepath.Join(dir, filepath.Base(source))
		if err = os.WriteFile(target, data, descriptorFileMode); err != nil {
			return fmt.Errorf("install descriptors: write %s: %w", target, err)
		}
	}
	return nil
}
