package extkit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const panelBundle = "ui"

func PackPanel(
	source string,
	out string,
) (
	path string,
	err error,
) {
	manifestPath := filepath.Join(source, manifestName)
	manifest, err := ReadManifest(manifestPath)
	if err != nil {
		return "", fmt.Errorf("pack panel: %w", err)
	}
	work := filepath.Join(out, workDir, manifest.ID)
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	stage := filepath.Join(work, stageDir)
	if err = os.MkdirAll(stage, dirMode); err != nil {
		return "", fmt.Errorf("pack panel: %w", err)
	}
	bundle := os.DirFS(filepath.Join(source, panelBundle))
	if err = os.CopyFS(filepath.Join(stage, panelBundle), bundle); err != nil {
		return "", fmt.Errorf("pack panel: %w", err)
	}
	return Pack(manifestPath, stage, out)
}
