package browser

import (
	"encoding/json"
	"fmt"
	"slices"
)

const (
	browserToolPrefix   = "browser_"
	browserTabField     = "tab"
	browserTimeoutField = "timeoutMs"
	browserNullJSON     = "null"
	browserEmptyJSON    = `""`
)

type browserSpec struct {
	arguments []string
	required  []string
	noTab     bool
}

func (s browserSpec) check(
	tool string,
	args json.RawMessage,
) (
	fields map[string]json.RawMessage,
	err error,
) {
	if err = json.Unmarshal(args, &fields); err != nil {
		return nil, fmt.Errorf("mcp: %s: arguments are not valid for this tool: %w", tool, err)
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	if err = s.rejectUnknown(tool, fields); err != nil {
		return nil, err
	}
	if err = s.requireAll(tool, fields); err != nil {
		return nil, err
	}
	return fields, nil
}

func (s browserSpec) rejectUnknown(
	tool string,
	fields map[string]json.RawMessage,
) (
	err error,
) {
	for name := range fields {
		if !s.accepts(name) {
			return fmt.Errorf("mcp: %s: unknown argument %q", tool, name)
		}
	}
	return nil
}

func (s browserSpec) accepts(
	name string,
) (
	accepted bool,
) {
	if name == browserTabField {
		return !s.noTab
	}
	return slices.Contains(s.arguments, name)
}

func (s browserSpec) requireAll(
	tool string,
	fields map[string]json.RawMessage,
) (
	err error,
) {
	for _, name := range s.required {
		value, present := fields[name]
		missing := !present || string(value) == browserNullJSON || string(value) == browserEmptyJSON
		if missing {
			return fmt.Errorf("mcp: %s: %s is required", tool, name)
		}
	}
	return nil
}

func browserSpecs() (
	specs map[string]browserSpec,
) {
	return map[string]browserSpec{
		"browser_open":       {arguments: []string{"url", "newTab"}, noTab: true},
		"browser_navigate":   {arguments: []string{"url"}, required: []string{"url"}},
		"browser_back":       {},
		"browser_forward":    {},
		"browser_reload":     {},
		"browser_snapshot":   {},
		"browser_click":      {arguments: []string{"ref"}, required: []string{"ref"}},
		"browser_type":       {arguments: []string{"ref", "text", "submit"}, required: []string{"ref", "text"}},
		"browser_press_key":  {arguments: []string{"key"}, required: []string{"key"}},
		"browser_scroll":     {arguments: []string{"ref", "direction"}},
		"browser_wait":       {arguments: []string{"condition", "value", browserTimeoutField}, required: []string{"condition"}},
		"browser_eval":       {arguments: []string{"js"}, required: []string{"js"}},
		"browser_close":      {},
		"browser_screenshot": {},
	}
}
