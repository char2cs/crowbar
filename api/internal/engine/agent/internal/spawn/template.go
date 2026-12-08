package spawn

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

const serversPlaceholder = "{mcp_servers}"

func Expand(
	text string,
	ctx model.TemplateCtx,
) string {
	return ctx.Replacer().Replace(text)
}

func ExpandValue(
	value any,
	ctx model.TemplateCtx,
	servers []string,
) any {
	switch typed := value.(type) {
	case string:
		return expandText(typed, ctx, servers)
	case map[string]any:
		return expandMap(typed, ctx, servers)
	case []any:
		return expandList(typed, ctx, servers)
	}
	return value
}

func expandText(
	text string,
	ctx model.TemplateCtx,
	servers []string,
) any {
	if text == serversPlaceholder {
		return serverEntries(servers, ctx)
	}
	return Expand(text, ctx)
}

func expandMap(
	entries map[string]any,
	ctx model.TemplateCtx,
	servers []string,
) (
	expanded map[string]any,
) {
	expanded = make(map[string]any, len(entries))
	for key, entry := range entries {
		expanded[key] = ExpandValue(entry, ctx, servers)
	}
	return expanded
}

func expandList(
	items []any,
	ctx model.TemplateCtx,
	servers []string,
) (
	expanded []any,
) {
	expanded = make([]any, len(items))
	for index, item := range items {
		expanded[index] = ExpandValue(item, ctx, servers)
	}
	return expanded
}
