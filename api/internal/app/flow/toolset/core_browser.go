package toolset

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const browserResolveDescription = "Lines starting with ⌖ are browser pointers the user pasted: they name page elements. " +
	"Resolve them with this tool before acting. Pass the pasted text (one or several pointers); " +
	"returns per element a fresh ref (usable with browser_click/browser_type) or 'gone', and optionally its text, html or computed styles."

const browserResolveSchema = `{"type":"object","properties":{` +
	`"pointer":{"type":"string","description":"The pasted pointer text, including its ⌖data line(s)."},` +
	`"detail":{"type":"string","enum":["refs","text","html","styles"],"description":"What to return besides the ref; default refs."}` +
	`},"required":["pointer"],"additionalProperties":false}`

func browserSpecs() []browserSpec {
	return []browserSpec{
		{
			name: "browser_open", noTab: true,
			description: "Open the built-in browser in this chat's pane, optionally at a URL. Reuses this chat's browser tab unless newTab is true. Returns the tab id.",
			props:       `"url":{"type":"string","description":"http(s) URL to load."},"newTab":{"type":"boolean","description":"Open an additional tab instead of reusing one."}`,
		},
		{
			name: "browser_navigate", required: []string{"url"},
			description: "Load a URL in a browser tab.",
			props:       `"url":{"type":"string"}`,
		},
		{name: "browser_back", description: "Go back in a browser tab's history."},
		{name: "browser_forward", description: "Go forward in a browser tab's history."},
		{name: "browser_reload", description: "Reload a browser tab."},
		{
			name:        "browser_snapshot",
			description: "Read the page as an accessibility-style text tree. Every actionable element carries a ref like [e12] that browser_click, browser_type and browser_scroll accept. Refs are only valid for the latest snapshot; the output is truncated with a marker when large.",
		},
		{
			name: "browser_click", required: []string{"ref"},
			description: "Click the element with this ref from the latest browser_snapshot.",
			props:       `"ref":{"type":"string"}`,
		},
		{
			name: "browser_type", required: []string{"ref", "text"},
			description: "Type text into the field with this ref, replacing its value; submit presses Enter afterwards.",
			props:       `"ref":{"type":"string"},"text":{"type":"string"},"submit":{"type":"boolean"}`,
		},
		{
			name: "browser_press_key", required: []string{"key"},
			description: "Press a key (e.g. Enter, Escape, Tab, ArrowDown) on the focused element.",
			props:       `"key":{"type":"string"}`,
		},
		{
			name:        "browser_scroll",
			description: "Scroll the page, or bring the element with ref into view.",
			props:       `"ref":{"type":"string"},"direction":{"type":"string","enum":["up","down","top","bottom"]}`,
		},
		{
			name: "browser_wait", required: []string{"condition"},
			description: "Wait until the page has loaded, a CSS selector exists, or text appears. Fails after timeoutMs (default 10000, max 30000).",
			props:       `"condition":{"type":"string","enum":["load","selector","text"]},"value":{"type":"string","description":"The selector or text; unused for load."},"timeoutMs":{"type":"integer"}`,
		},
		{
			name: "browser_eval", required: []string{"js"},
			description: "Run JavaScript in the page and return its JSON-serializable result. The code is the body of an async function: use return to give a value back.",
			props:       `"js":{"type":"string"}`,
		},
		{name: "browser_close", description: "Close a browser tab."},
	}
}

func browserTools() (
	tools []mcp.Tool,
) {
	tools = []mcp.Tool{
		{
			Name:        "browser_tabs",
			Description: "List this chat's browser tabs: id, url, title, loading.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
		},
		browserSpec{
			name:        "browser_screenshot",
			description: "Take a PNG screenshot of a browser tab's visible viewport.",
		}.tool(),
		{
			Name:        "browser_resolve",
			Description: browserResolveDescription,
			InputSchema: json.RawMessage(browserResolveSchema),
		},
	}
	for _, spec := range browserSpecs() {
		tools = append(tools, spec.tool())
	}
	return tools
}
