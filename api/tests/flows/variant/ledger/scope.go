package ledger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrUnresolved = errors.New("variant: reference has no value yet")

type Scope struct {
	values   map[string]any
	testdata string
}

func NewScope(
	testdata string,
) *Scope {
	return &Scope{values: map[string]any{}, testdata: testdata}
}

func (s *Scope) Set(
	name string,
	value any,
) {
	s.values[name] = value
}

func (s *Scope) Expand(
	value any,
) (
	expanded any,
	err error,
) {
	switch typed := value.(type) {
	case string:
		return s.expandText(typed)
	case map[string]any:
		return s.ExpandMap(typed)
	case []any:
		return s.expandList(typed)
	default:
		return value, nil
	}
}

func (s *Scope) ExpandMap(
	values map[string]any,
) (
	expanded map[string]any,
	err error,
) {
	if values == nil {
		return nil, nil
	}
	expanded = make(map[string]any, len(values))
	for key, value := range values {
		if expanded[key], err = s.Expand(value); err != nil {
			return nil, err
		}
	}
	return expanded, nil
}

func (s *Scope) ExpandText(
	text string,
) (
	expanded string,
	err error,
) {
	value, err := s.expandText(text)
	if err != nil {
		return "", err
	}
	return fmt.Sprint(value), nil
}

func (s *Scope) ExpandReported(
	text string,
) (
	expanded string,
	err error,
) {
	expanded, err = s.ExpandText(text)
	given, isPath := s.values[kind.WorkdirName].(string)
	if err != nil || !isPath {
		return expanded, err
	}
	real, err := filepath.EvalSymlinks(given)
	if err != nil {
		return "", fmt.Errorf("expand %q: %w", text, err)
	}
	return strings.ReplaceAll(expanded, given, real), nil
}

func (s *Scope) ExpandTexts(
	texts []string,
) (
	expanded []string,
	err error,
) {
	for _, text := range texts {
		next, expandErr := s.ExpandText(text)
		if expandErr != nil {
			return nil, expandErr
		}
		expanded = append(expanded, next)
	}
	return expanded, nil
}

func (s *Scope) expandList(
	values []any,
) (
	expanded []any,
	err error,
) {
	for _, value := range values {
		next, expandErr := s.Expand(value)
		if expandErr != nil {
			return nil, expandErr
		}
		expanded = append(expanded, next)
	}
	return expanded, nil
}

func (s *Scope) expandText(
	text string,
) (
	expanded any,
	err error,
) {
	names := scenario.References(text)
	if len(names) == 0 {
		return text, nil
	}
	if text == scenario.Reference(names[0]) {
		return s.lookup(names[0])
	}
	for _, name := range names {
		value, lookupErr := s.lookup(name)
		if lookupErr != nil {
			return nil, lookupErr
		}
		text = strings.ReplaceAll(text, scenario.Reference(name), fmt.Sprint(value))
	}
	return text, nil
}

func (s *Scope) lookup(
	name string,
) (
	value any,
	err error,
) {
	if value, found := s.values[name]; found {
		return value, nil
	}
	if relative, isFixture := scenario.IsFixtureReference(name); isFixture {
		return filepath.Join(s.testdata, filepath.FromSlash(relative)), nil
	}
	return nil, fmt.Errorf("expand %q: %w", name, ErrUnresolved)
}

func (s *Scope) ReadFixture(
	relative string,
) (
	content string,
	err error,
) {
	root, err := os.OpenRoot(s.testdata)
	if err != nil {
		return "", fmt.Errorf("read fixture %q: %w", relative, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	body, err := root.ReadFile(filepath.FromSlash(relative))
	if err != nil {
		return "", fmt.Errorf("read fixture %q: %w", relative, err)
	}
	return string(body), nil
}
