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
	"sort"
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

func TestOverride_IsTheHomeEnvVarAsGiven(t *testing.T) {
	cases := map[string]string{
		"unset":    "",
		"absolute": filepath.Join(t.TempDir(), "given"),
		"relative": "rel/dir",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(EnvVar, value)

			assert.Equal(t, value, Override())
		})
	}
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

const retiredResolverPattern = `^(HomeEnvVar|Default(Crowbar)?Home(Path)?|Get(Home|StateDir|Events|Store|Config)Path(At)?)$`

type homeScan struct {
	t         *testing.T
	apiRoot   string
	scanned   int
	offenders map[string][]string
}

func (s *homeScan) visit(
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
	rel := filepath.ToSlash(mustRel(s.t, s.apiRoot, path))
	if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
		return nil
	}
	s.scanned++
	if strings.HasPrefix(rel, "internal/core/home/") {
		return nil
	}
	file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if parseErr != nil {
		return fmt.Errorf("parse %s: %w", rel, parseErr)
	}
	if reasons := resolverUses(file); len(reasons) > 0 {
		s.offenders[rel] = reasons
	}
	return nil
}

func TestOnlyHomeResolvesTheCrowbarHome(t *testing.T) {
	apiRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)

	scan := &homeScan{t: t, apiRoot: apiRoot, offenders: map[string][]string{}}
	require.NoError(t, filepath.WalkDir(apiRoot, scan.visit))

	require.Greater(t, scan.scanned, 100, "a walk that scanned almost nothing proves nothing")
	t.Logf("scanned %d non-test Go files", scan.scanned)
	for _, line := range describe(scan.offenders) {
		t.Errorf("%s: resolve the Crowbar home through core/home; nothing outside it may name it", line)
	}
}

func parseSource(
	t *testing.T,
	src string,
) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.SkipObjectResolution)
	require.NoError(t, err)
	return file
}

func TestResolverUses_FlagsEachShapeOfResolver(t *testing.T) {
	file := parseSource(t, `package x
import "os"
const a = "CROWBAR_HOME"
var b = ".crowbar"
var c = "/.crowbar/x"
var d = ".crowbar/state"
var e = os.Getenv(metadata.HomeEnvVar)
var f = metadata.GetStorePath("/h")
func DefaultHome() {}
`)

	assert.Len(t, resolverUses(file), 7)
}

func TestResolverUses_FlagsReadingTheEnvVarDirectly(t *testing.T) {
	file := parseSource(t, `package x
import (
	"os"
	"github.com/char2cs/crowbar/api/internal/core/home"
)
var a = os.Getenv(home.EnvVar)
var b, ok = os.LookupEnv(home.EnvVar)
`)

	assert.Equal(t, []string{"os.Getenv of the home env var", "os.LookupEnv of the home env var"}, resolverUses(file))
}

func TestResolverUses_IgnoresNearMisses(t *testing.T) {
	file := parseSource(t, `package x
var a = ".crowbar-replace-*"
var b = "my.crowbar"
var c = "crowbar.sock"
var d = "CROWBAR_HOME is not set"
var e = metadata.GetVersion()
`)

	assert.Empty(t, resolverUses(file))
}

func skipDir(
	name string,
) error {
	isFixture := name == "testdata" || name == "node_modules"
	if isFixture || strings.HasPrefix(name, ".") {
		return filepath.SkipDir
	}
	return nil
}

func mustRel(
	t *testing.T,
	base string,
	path string,
) string {
	t.Helper()
	rel, err := filepath.Rel(base, path)
	require.NoError(t, err)
	return rel
}

type usageCollector struct {
	retired *regexp.Regexp
	seen    map[string]bool
	reasons []string
}

func (c *usageCollector) note(
	reason string,
) {
	if c.seen[reason] {
		return
	}
	c.seen[reason] = true
	c.reasons = append(c.reasons, reason)
}

func (c *usageCollector) inspect(
	n ast.Node,
) bool {
	switch node := n.(type) {
	case *ast.BasicLit:
		c.noteLiteral(node)
	case *ast.Ident:
		c.noteIdent(node)
	case *ast.CallExpr:
		c.noteCall(node)
	}
	return true
}

func (c *usageCollector) noteLiteral(
	lit *ast.BasicLit,
) {
	if lit.Kind == token.STRING && namesTheHome(lit.Value) {
		c.note("literal " + lit.Value)
	}
}

func (c *usageCollector) noteIdent(
	ident *ast.Ident,
) {
	if c.retired.MatchString(ident.Name) {
		c.note("identifier " + ident.Name)
	}
}

func (c *usageCollector) noteCall(
	call *ast.CallExpr,
) {
	if fn := readsEnvVar(call); fn != "" {
		c.note("os." + fn + " of the home env var")
	}
}

func resolverUses(
	file *ast.File,
) []string {
	c := &usageCollector{
		retired: regexp.MustCompile(retiredResolverPattern),
		seen:    map[string]bool{},
	}
	ast.Inspect(file, c.inspect)
	return c.reasons
}

func readsEnvVar(
	call *ast.CallExpr,
) string {
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	pkg, ok := fn.X.(*ast.Ident)
	if !ok || pkg.Name != "os" {
		return ""
	}
	arg, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok || arg.Sel.Name != "EnvVar" {
		return ""
	}
	if fn.Sel.Name != "Getenv" && fn.Sel.Name != "LookupEnv" {
		return ""
	}
	return fn.Sel.Name
}

func isPathSeparator(
	r rune,
) bool {
	return r == '/' || r == '\\'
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
	return slices.Contains(strings.FieldsFunc(value, isPathSeparator), ".crowbar")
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
	sort.Strings(files)
	lines = make([]string, 0, len(files))
	for _, file := range files {
		lines = append(lines, file+": "+strings.Join(offenders[file], ", "))
	}
	return lines
}
