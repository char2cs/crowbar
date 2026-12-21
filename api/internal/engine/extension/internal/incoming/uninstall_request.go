package incoming

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const (
	requestPrefix = "uninstall-"
	requestSuffix = ".json"
)

type UninstallRequest struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

func IsUninstallRequest(
	path string,
) bool {
	name := filepath.Base(path)
	return strings.HasPrefix(name, requestPrefix) && strings.HasSuffix(name, requestSuffix)
}

func ReadUninstallRequest(
	path string,
) (
	request UninstallRequest,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return request, err
	}
	err = json.Unmarshal(raw, &request)
	return request, err
}
