package binpath

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	darwinOS            = "darwin"
	shimDir             = "/usr/bin"
	developerSelectLink = "/var/db/xcode_select_link"
	developerBinDir     = "usr/bin"
	developerDirCap     = 4
)

type Resolver struct {
	mu    sync.Mutex
	found map[string]string
}

func NewResolver() *Resolver {
	return &Resolver{found: make(map[string]string)}
}

func (r *Resolver) Program(
	name string,
) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if path, ok := r.found[name]; ok {
		return path
	}
	path := lookup(name)
	r.found[name] = path
	return path
}

func (r *Resolver) Resolve(
	name string,
) string {
	return r.Program(name)
}

func lookup(
	name string,
) string {
	return resolveProgram(name, Resolve(name), runtime.GOOS, candidateDeveloperDirs())
}

func (r *Resolver) Recover(
	name string,
) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	stale, ok := r.found[name]
	if !ok || !pathVanished(stale) {
		return false
	}
	path := lookup(name)
	r.found[name] = path
	return path != stale
}

func (r *Resolver) Invalidate(
	name string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.found, name)
}

func pathVanished(
	path string,
) bool {
	return filepath.IsAbs(path) && !isExecutableFile(path)
}

func resolveProgram(
	name string,
	found string,
	goos string,
	dirs []string,
) string {
	isShim := goos == darwinOS && found == filepath.Join(shimDir, name)
	if !isShim {
		return found
	}
	if direct := developerProgram(name, dirs); direct != "" {
		return direct
	}
	return found
}

func developerProgram(
	name string,
	dirs []string,
) string {
	for _, dir := range dirs {
		candidate := filepath.Join(dir, developerBinDir, name)
		if isExecutableFile(candidate) {
			return candidate
		}
	}
	return ""
}

func candidateDeveloperDirs() []string {
	dirs := make([]string, 0, developerDirCap)
	if dir := os.Getenv("DEVELOPER_DIR"); dir != "" {
		dirs = append(dirs, dir)
	}
	if dir, err := os.Readlink(developerSelectLink); err == nil {
		dirs = append(dirs, dir)
	}
	return append(dirs,
		"/Library/Developer/CommandLineTools",
		"/Applications/Xcode.app/Contents/Developer",
	)
}
