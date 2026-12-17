package home

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve_RootsEverythingAtCrowbarHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv(EnvVar, root)

	h, err := Resolve()
	require.NoError(t, err)

	assert.Equal(t, root, h.Root())
	assert.Equal(t, filepath.Join(root, "state"), h.State())
	assert.Equal(t, filepath.Join(root, "state", "events"), h.Events())
	assert.Equal(t, filepath.Join(root, "state", "store"), h.Store())
	assert.Equal(t, filepath.Join(root, "state", "content"), h.Content())
	assert.Equal(t, filepath.Join(root, "logs", "daemon.log"), h.DaemonLog())
	assert.Equal(t, filepath.Join(root, "config.yaml"), h.Config())
	assert.Equal(t, filepath.Join(root, "LAYOUT"), h.LayoutFile())
	assert.Equal(t, filepath.Join(root, "state", ".lock"), h.LockFile())
	assert.Equal(t, filepath.Join(root, "migrate"), h.MigrateDir())
}

func TestResolve_RejectsARelativeCrowbarHome(t *testing.T) {
	t.Setenv(EnvVar, "rel/dir")

	_, err := Resolve()

	require.ErrorIs(t, err, errRelative)
}

func TestResolve_DefaultsToDotCrowbarUnderTheUserHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("HOME does not set the user home on windows")
	}
	userHome := t.TempDir()
	t.Setenv(EnvVar, "")
	t.Setenv("HOME", userHome)

	h, err := Resolve()
	require.NoError(t, err)

	assert.Equal(t, filepath.Join(userHome, ".crowbar"), h.Root())
}

func TestDefaultRootIn_IsDotCrowbarUnderTheUserHome(t *testing.T) {
	assert.Equal(t, filepath.Join("/u", ".crowbar"), DefaultRootIn("/u"))
}

func TestResolve_RefusesAHomeOutsideTempInATestBinary(t *testing.T) {
	t.Setenv(EnvVar, realHomeDirOrSkip(t))

	_, err := Resolve()

	require.ErrorIs(t, err, errOutsideTemp)
}

func TestAt_RefusesAHomeOutsideTempInATestBinary(t *testing.T) {
	_, err := At(filepath.Join(realHomeDirOrSkip(t), ".crowbar"))

	require.ErrorIs(t, err, errOutsideTemp)
}

func TestAt_AcceptsAHomeUnderTemp(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")

	h, err := At(root)
	require.NoError(t, err)

	assert.Equal(t, root, h.Root())
}

func TestAt_AcceptsASiblingNamedLikeAParentUnderTemp(t *testing.T) {
	root := filepath.Join(os.TempDir(), "..x", "home")

	h, err := At(root)
	require.NoError(t, err)

	assert.Equal(t, root, h.Root())
}

func TestAt_RefusesTheTempDirsParent(t *testing.T) {
	_, err := At(filepath.Dir(filepath.Clean(os.TempDir())))

	require.ErrorIs(t, err, errOutsideTemp)
}

func TestAt_RejectsARelativeRoot(t *testing.T) {
	_, err := At("rel/dir")

	require.ErrorIs(t, err, errRelative)
}

func TestAt_AndResolve_NeverCreateTheHome(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "not", "yet")
	t.Setenv(EnvVar, root)

	_, atErr := At(root)
	_, resolveErr := Resolve()
	require.NoError(t, atErr)
	require.NoError(t, resolveErr)

	assert.NoDirExists(t, filepath.Join(base, "not"))
}

func TestResolveDir_IsAtForADirAndResolveWithout(t *testing.T) {
	override := filepath.Join(t.TempDir(), "override")
	given := filepath.Join(t.TempDir(), "given")
	t.Setenv(EnvVar, override)

	h, err := ResolveDir(given)
	require.NoError(t, err)
	assert.Equal(t, given, h.Root())

	h, err = ResolveDir("")
	require.NoError(t, err)
	assert.Equal(t, override, h.Root())

	_, err = ResolveDir("relative")
	require.ErrorIs(t, err, errRelative)
}

func TestIsDefault_IsTrueOnlyForTheUsersOwnHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("HOME does not set the user home on windows")
	}
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)

	cases := map[string]bool{
		"":                                  true,
		filepath.Join(userHome, ".crowbar"): true,
		filepath.Join(userHome, ".crowbar") + "/": true,
		filepath.Join(userHome, "elsewhere"):      false,
	}
	for override, want := range cases {
		t.Setenv(EnvVar, override)

		h, err := Resolve()
		require.NoError(t, err)

		assert.Equal(t, want, h.IsDefault(), "CROWBAR_HOME=%q", override)
	}
}

func realHomeDirOrSkip(t *testing.T) string {
	t.Helper()
	current, err := user.Current()
	if err != nil || current.HomeDir == "" {
		t.Skip("no account home directory to pin the guard against")
	}
	if underDir(os.TempDir(), current.HomeDir) {
		t.Skip("the account home is under os.TempDir()")
	}
	return current.HomeDir
}

const (
	retiredResolverPattern = `^(HomeEnvVar|Default(Crowbar)?Home(Path)?|Get(Home|StateDir|Events|Store|Config)Path(At)?)$`
	minScannedFiles        = 100
	homeDirName            = ".crowbar"
)

func retiredResolver() *regexp.Regexp {
	return regexp.MustCompile(retiredResolverPattern)
}

func TestOnlyHomeResolvesTheCrowbarHome(t *testing.T) {
	apiRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)

	files := productionGoFiles(t, apiRoot)
	offenders := map[string][]string{}
	for _, rel := range files {
		if strings.HasPrefix(rel, "internal/core/home/") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(apiRoot, rel), nil, parser.SkipObjectResolution)
		require.NoError(t, err, "parse %s", rel)
		if reasons := resolverUses(file); len(reasons) > 0 {
			offenders[rel] = reasons
		}
	}

	require.Greater(t, len(files), minScannedFiles, "a walk that scanned almost nothing proves nothing")
	for _, line := range describe(offenders) {
		t.Errorf("%s: resolve the Crowbar home through core/home; nothing outside it may name it", line)
	}
}

func productionGoFiles(
	t *testing.T,
	root string,
) (files []string) {
	t.Helper()
	err := filepath.WalkDir(root, func(
		path string,
		d fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return skipDir(d.Name())
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return fmt.Errorf("relative path of %s: %w", path, err)
		}
		if isProductionGo(rel) {
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	require.NoError(t, err)
	return files
}

func isProductionGo(
	rel string,
) bool {
	return strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go")
}

func parseSnippet(
	t *testing.T,
	src string,
) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.SkipObjectResolution)
	require.NoError(t, err)
	return file
}

func TestResolverUses(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "every shape of resolver",
			src: `package x
import "os"
const a = "CROWBAR_HOME"
var b = ".crowbar"
var c = "/.crowbar/x"
var d = ".crowbar/state"
var e = os.Getenv(metadata.HomeEnvVar)
var f = metadata.GetStorePath("/h")
func DefaultHome() {}
`,
			want: []string{
				`literal "CROWBAR_HOME"`,
				`literal ".crowbar"`,
				`literal "/.crowbar/x"`,
				`literal ".crowbar/state"`,
				"identifier HomeEnvVar",
				"identifier GetStorePath",
				"identifier DefaultHome",
			},
		},
		{
			name: "reading the env var directly",
			src: `package x
import (
	"os"
	"github.com/char2cs/crowbar/api/internal/core/home"
)
var a = os.Getenv(home.EnvVar)
var b, ok = os.LookupEnv(home.EnvVar)
`,
			want: []string{"os.Getenv of the home env var", "os.LookupEnv of the home env var"},
		},
		{
			name: "near misses",
			src: `package x
var a = ".crowbar-replace-*"
var b = "my.crowbar"
var c = "crowbar.sock"
var d = "CROWBAR_HOME is not set"
var e = metadata.GetVersion()
`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, resolverUses(parseSnippet(t, tc.src)))
		})
	}
}

func skipDir(
	name string,
) error {
	skipped := name == "testdata" || name == "node_modules"
	if skipped || strings.HasPrefix(name, ".") {
		return filepath.SkipDir
	}
	return nil
}

func resolverUses(
	file *ast.File,
) (reasons []string) {
	retired := retiredResolver()
	ast.Inspect(file, func(n ast.Node) bool {
		if reason := resolverReason(n, retired); reason != "" && !slices.Contains(reasons, reason) {
			reasons = append(reasons, reason)
		}
		return true
	})
	return reasons
}

func resolverReason(
	n ast.Node,
	retired *regexp.Regexp,
) string {
	switch node := n.(type) {
	case *ast.BasicLit:
		return literalReason(node)
	case *ast.Ident:
		return identReason(node, retired)
	case *ast.CallExpr:
		return callReason(node)
	}
	return ""
}

func literalReason(
	node *ast.BasicLit,
) string {
	if node.Kind == token.STRING && namesTheHome(node.Value) {
		return "literal " + node.Value
	}
	return ""
}

func identReason(
	node *ast.Ident,
	retired *regexp.Regexp,
) string {
	if retired.MatchString(node.Name) {
		return "identifier " + node.Name
	}
	return ""
}

func callReason(
	node *ast.CallExpr,
) string {
	if fn := readsEnvVar(node); fn != "" {
		return "os." + fn + " of the home env var"
	}
	return ""
}

func readsEnvVar(
	call *ast.CallExpr,
) string {
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	if !isOSEnvReader(fn) {
		return ""
	}
	arg, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok || arg.Sel.Name != "EnvVar" {
		return ""
	}
	return fn.Sel.Name
}

func isOSEnvReader(
	fn *ast.SelectorExpr,
) bool {
	pkg, ok := fn.X.(*ast.Ident)
	if !ok || pkg.Name != "os" {
		return false
	}
	return slices.Contains([]string{"Getenv", "LookupEnv"}, fn.Sel.Name)
}

func namesTheHome(
	quoted string,
) bool {
	value, err := strconv.Unquote(quoted)
	if err != nil {
		return false
	}
	if value == EnvVar {
		return true
	}
	segments := strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == '\\' })
	return slices.Contains(segments, homeDirName)
}

func describe(
	offenders map[string][]string,
) (
	lines []string,
) {
	files := make([]string, 0, len(offenders))
	for file := range offenders {
		files = append(files, file)
	}
	slices.Sort(files)
	lines = make([]string, 0, len(files))
	for _, file := range files {
		lines = append(lines, file+": "+strings.Join(offenders[file], ", "))
	}
	return lines
}
