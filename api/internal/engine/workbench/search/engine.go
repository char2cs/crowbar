package search

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/match"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/replace"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/walk"
)

var ErrPathOutsideWorkspace = problem.New(problem.InvalidArgument, "path is outside the workspace")

var ErrBadPattern = problem.New(problem.InvalidArgument, "invalid search pattern")

type Engine struct {
	exclude    []string
	maxResults int
}

func New(
	exclude []string,
	maxResults int,
) *Engine {
	return &Engine{exclude: exclude, maxResults: maxResults}
}

const (
	binarySampleSize = 8192
	scannerBufSize   = 512 * 1024
	fileScopePrefix  = "file:"
	drainLabel       = "search.drainChannel"
)

func (e *Engine) Search(
	ctx context.Context,
	root string,
	req Request,
	skipper Skipper,
) (
	resp Response,
	err error,
) {
	re, err := match.BuildPattern(req.Query, match.PatternOptions{
		CaseSensitive: req.CaseSensitive,
		WholeWord:     req.WholeWord,
		Regex:         req.Regex,
	})
	if err != nil {
		return Response{}, fmt.Errorf("%w: %w", ErrBadPattern, err)
	}

	paths, err := walk.Walk(ctx, root, walk.Exclude(e.exclude, skipper), req.Include, req.Exclude)
	if errors.Is(err, walk.ErrBadGlob) {
		return Response{}, fmt.Errorf("%w: %w", ErrBadPattern, err)
	}
	if err != nil {
		return Response{}, fmt.Errorf("search: walk: %w", err)
	}

	return collect(paths, root, re, e.maxResults), nil
}

func (e *Engine) Replace(
	ctx context.Context,
	root string,
	req ReplaceRequest,
	skipper Skipper,
) error {
	re, err := match.BuildPattern(req.Query, match.PatternOptions{
		CaseSensitive: req.CaseSensitive,
		WholeWord:     req.WholeWord,
		Regex:         req.Regex,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBadPattern, err)
	}

	targets, err := e.replaceTargets(ctx, root, req, skipper)
	if err != nil {
		return err
	}

	for _, absPath := range targets {
		if err := replace.ApplyToFile(absPath, re, req.Replacement); err != nil {
			return fmt.Errorf("search: replace %s: %w", absPath, err)
		}
	}
	return nil
}

func collect(
	paths <-chan string,
	root string,
	re *regexp.Regexp,
	maxResults int,
) Response {
	var results []Result

	for absPath := range paths {
		if len(results) >= maxResults {
			drainChannel(paths)
			return Response{Results: results, Truncated: true}
		}

		fileResults, err := searchFile(absPath, root, re)
		if err != nil {
			continue
		}

		remaining := maxResults - len(results)
		if len(fileResults) > remaining {
			results = append(results, fileResults[:remaining]...)
			drainChannel(paths)
			return Response{Results: results, Truncated: true}
		}
		results = append(results, fileResults...)
	}

	return Response{Results: results}
}

func searchFile(
	absPath string,
	root string,
	re *regexp.Regexp,
) (
	results []Result,
	err error,
) {
	f, err := os.Open(filepath.Clean(absPath))
	if err != nil {
		return nil, fmt.Errorf("search: open %s: %w", absPath, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	sample := make([]byte, binarySampleSize)
	n, err := f.Read(sample)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("search: read sample %s: %w", absPath, err)
	}
	if match.IsBinary(sample[:n]) {
		return nil, nil
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("search: seek %s: %w", absPath, err)
	}

	return scanLines(f, relativePath(root, absPath), re)
}

func scanLines(
	r io.Reader,
	relPath string,
	re *regexp.Regexp,
) (
	results []Result,
	err error,
) {
	lineNum := 0
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, scannerBufSize), scannerBufSize)

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		for _, sp := range match.FindMatches(re, line) {
			results = append(results, Result{
				FilePath:   relPath,
				LineNumber: lineNum,
				LineText:   line,
				MatchStart: sp.Start,
				MatchEnd:   sp.End,
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("search: scan %s: %w", relPath, err)
	}
	return results, nil
}

func relativePath(
	root string,
	absPath string,
) string {
	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		rel = absPath
	}
	return filepath.ToSlash(rel)
}

func (e *Engine) replaceTargets(
	ctx context.Context,
	root string,
	req ReplaceRequest,
	skipper Skipper,
) (
	targets []string,
	err error,
) {
	if strings.HasPrefix(req.Scope, fileScopePrefix) {
		return fileTarget(root, strings.TrimPrefix(req.Scope, fileScopePrefix))
	}

	paths, err := walk.Walk(ctx, root, walk.Exclude(e.exclude, skipper), nil, nil)
	if err != nil {
		return nil, fmt.Errorf("search: walk: %w", err)
	}
	for p := range paths {
		targets = append(targets, p)
	}
	return targets, nil
}

func fileTarget(
	root string,
	rel string,
) (
	targets []string,
	err error,
) {
	abs := filepath.Join(root, rel)
	if !strings.HasPrefix(abs, filepath.Clean(root)+string(os.PathSeparator)) {
		return nil, fmt.Errorf("%w: %s", ErrPathOutsideWorkspace, rel)
	}
	return []string{abs}, nil
}

func drainChannel(
	ch <-chan string,
) {
	go func() {
		defer safego.Recover(drainLabel)
		for range ch {
		}
	}()
}
