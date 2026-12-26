//go:build testhooks

package proxy

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	tokenPath    = "/testhooks/token"
	tokenField   = "token"
	tokenFile    = "hook.curl"
	headerPrefix = `header = "X-Crowbar-Runner-Token: `
	headerSuffix = `"`
	runnersDir   = "runners"
	runnerJoiner = "-"
)

var errTokenNotFound = errors.New("no runner token file for the runner")

func readsToken(
	next http.Handler,
	home string,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != tokenPath {
			next.ServeHTTP(w, r)
			return
		}
		segid, status := runnerOf(next, r)
		if status != http.StatusOK {
			http.Error(w, http.StatusText(status), status)
			return
		}
		token, err := runnerToken(home, segid)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		}
		writeField(w, tokenField, token)
	})
}

func runnerToken(
	home string,
	segid string,
) (
	token string,
	err error,
) {
	if segid == "" {
		return "", fmt.Errorf("read token: %w", errTokenNotFound)
	}
	var found string
	walkErr := filepath.WalkDir(home, func(
		path string,
		entry fs.DirEntry,
		visitErr error,
	) error {
		if visitErr != nil {
			return visitErr
		}
		if isTokenFile(entry) && ownsToken(path, segid) {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	if walkErr != nil || found == "" {
		return "", fmt.Errorf("read token: %w", errors.Join(errTokenNotFound, walkErr))
	}
	relative, err := filepath.Rel(home, found)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	raw, err := root.ReadFile(relative)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	return tokenOf(string(raw))
}

func tokenOf(
	config string,
) (
	token string,
	err error,
) {
	for line := range strings.Lines(config) {
		value, found := strings.CutPrefix(strings.TrimSpace(line), headerPrefix)
		if found {
			return strings.TrimSuffix(value, headerSuffix), nil
		}
	}
	return "", fmt.Errorf("read token: %w", errTokenNotFound)
}

func ownsToken(
	path string,
	segid string,
) bool {
	dir := filepath.Dir(path)
	inRunners := filepath.Base(filepath.Dir(dir)) == runnersDir
	return inRunners && strings.HasPrefix(filepath.Base(dir), segid+runnerJoiner)
}

func isTokenFile(
	entry fs.DirEntry,
) bool {
	return !entry.IsDir() && entry.Name() == tokenFile
}
