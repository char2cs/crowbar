package hookurl

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	runDirName               = "run"
	endpointName             = "hooks.url"
	tempSuffix               = ".tmp"
	lineEnd                  = "\n"
	dirMode      os.FileMode = 0o700
	fileMode     os.FileMode = 0o600
)

func Publish(
	home string,
	url string,
) (err error) {
	path := endpointFile(home)
	if err = os.MkdirAll(filepath.Dir(path), dirMode); err == nil {
		err = writeAtomically(path, url+lineEnd)
	}
	if err != nil {
		return fmt.Errorf("hookurl: publish: %w", err)
	}
	return nil
}

func Read(
	home string,
) (
	url string,
	err error,
) {
	content, err := os.ReadFile(endpointFile(home))
	if err != nil {
		return "", fmt.Errorf("hookurl: read endpoint: %w", err)
	}
	return strings.TrimSpace(string(content)), nil
}

func endpointFile(
	home string,
) string {
	return filepath.Join(home, runDirName, endpointName)
}

func writeAtomically(
	path string,
	content string,
) error {
	temp := path + tempSuffix
	if err := os.WriteFile(temp, []byte(content), fileMode); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
