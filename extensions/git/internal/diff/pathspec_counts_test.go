package diff_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

const (
	pathspecFiles  = 1500
	pathspecPrefix = ":(top,literal)"
	pathPadding    = 90
	headCommit     = "abc\n"
)

func manyPaths() (paths []string) {
	paths = make([]string, pathspecFiles)
	for i := range paths {
		paths[i] = fmt.Sprintf("dir/%04d-%s", i, strings.Repeat("x", pathPadding))
	}
	return paths
}

type recountGit struct {
	listing string
	chunks  [][]string
}

func (g *recountGit) reply(args []string) (
	out cli.Result,
	err error,
) {
	switch {
	case args[0] == "rev-parse":
		return cli.Result{Stdout: headCommit}, nil
	case slices.Contains(args, "--name-status"):
		return cli.Result{Stdout: g.listing}, nil
	case isRecount(args):
		return g.recount(args), nil
	}
	return cli.Result{}, nil
}

func isRecount(args []string) bool {
	return slices.Contains(args, "--numstat") && !slices.Contains(args, "abc")
}

func (g *recountGit) recount(args []string) (out cli.Result) {
	specs := args[slices.Index(args, "--")+1:]
	g.chunks = append(g.chunks, specs)
	var counted strings.Builder
	for _, spec := range specs {
		counted.WriteString("1\t0\t" + strings.TrimPrefix(spec, pathspecPrefix) + "\x00")
	}
	return cli.Result{Stdout: counted.String()}
}

func (g *recountGit) recounted() (paths []string) {
	for _, chunk := range g.chunks {
		for _, spec := range chunk {
			paths = append(paths, strings.TrimPrefix(spec, pathspecPrefix))
		}
	}
	return paths
}

func TestFilesChunkTheRecountOfStaleFiles(t *testing.T) {
	paths := manyPaths()
	var listing strings.Builder
	for _, path := range paths {
		listing.WriteString("M\x00" + path + "\x00")
	}
	recorder := &recountGit{listing: listing.String()}
	files, err := diff.New(diff.NewFuncGit(recorder.reply)).Files("/repo", "base")
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if len(recorder.chunks) < 2 {
		t.Fatalf("recount ran in %d chunks, want at least 2", len(recorder.chunks))
	}
	if !slices.Equal(recorder.recounted(), paths) {
		t.Fatalf("recounted %d paths, want %d in order", len(recorder.recounted()), len(paths))
	}
	for _, file := range files {
		if file.Additions != 1 {
			t.Fatalf("%s additions = %d, want 1", file.Path, file.Additions)
		}
	}
}

func TestFilesFailWhenTheRecountFails(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		statusKey:                          {},
		"rev-parse HEAD":                   {Stdout: headCommit},
		"diff --name-status -M -z base --": {Stdout: nul("M", "a.txt")},
		"diff --numstat -M -z base abc --": {},
		"diff --numstat -M -z base -- " + pathspecPrefix + "a.txt": {ExitCode: 128, Stderr: "fatal: bad"},
	})
	if _, err := diff.New(git).Files("/repo", "base"); err == nil {
		t.Fatal("files succeeded on a failing recount")
	}
}
