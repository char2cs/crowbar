package double

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func FlowsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func APIDir() string {
	return filepath.Join(FlowsDir(), "..", "..")
}

func FixtureSpace() string {
	return filepath.Join(FlowsDir(), "fixture", "spaces", "main")
}

func ProviderScripts() string {
	return filepath.Join(FlowsDir(), "fixture", "providers")
}

func Tables() fs.FS {
	return os.DirFS(filepath.Join(FlowsDir(), "binding"))
}
