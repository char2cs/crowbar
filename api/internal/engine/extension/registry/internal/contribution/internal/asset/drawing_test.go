package asset_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/asset"
)

type drawingCase struct {
	name   string
	svg    string
	refuse string
}

func (tt drawingCase) run(
	t *testing.T,
) {
	err := asset.Drawing([]byte(tt.svg))

	if tt.refuse == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, tt.refuse)
}

func wrapped(
	inside string,
) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">` + inside + `</svg>`
}

func TestDrawing(t *testing.T) {
	tests := []drawingCase{
		{name: "a path", svg: wrapped(`<path d="M1 1h14" stroke="currentColor"/>`)},
		{name: "a declaration and a comment", svg: `<?xml version="1.0"?><!-- icon -->` + wrapped(`<title>Log</title>`)},
		{name: "a gradient used inside", svg: wrapped(`<defs><linearGradient id="a"><stop offset="0"/></linearGradient></defs><rect fill="url(#a)"/>`)},
		{name: "a shape used again", svg: wrapped(`<defs><circle id="c" r="1"/></defs><use href="#c"/>`)},
		{name: "a script", svg: wrapped(`<script>alert(1)</script>`), refuse: "script"},
		{name: "a handler", svg: wrapped(`<path onload="alert(1)"/>`), refuse: "onload"},
		{name: "a handler on the root", svg: `<svg onclick="x()"/>`, refuse: "onclick"},
		{name: "a link out", svg: wrapped(`<use href="https://a.test/i.svg#x"/>`), refuse: "href"},
		{name: "an xlink out", svg: `<svg xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="//a.test/x"/></svg>`, refuse: "href"},
		{name: "a picture from outside", svg: wrapped(`<image href="https://a.test/i.png"/>`), refuse: "image"},
		{name: "an anchor", svg: wrapped(`<a href="#x"/>`), refuse: `"a"`},
		{name: "an embedded page", svg: wrapped(`<foreignObject><iframe/></foreignObject>`), refuse: "foreignObject"},
		{name: "a style sheet", svg: wrapped(`<style>@import url(https://a.test/x.css);</style>`), refuse: "style"},
		{name: "a paint from outside", svg: wrapped(`<rect fill="url(https://a.test/x.svg#a)"/>`), refuse: "fill"},
		{name: "a paint from outside, in capitals", svg: wrapped(`<rect style="fill: URL('//a.test/x')"/>`), refuse: "style"},
		{name: "a paint hidden by an escape", svg: wrapped(`<rect style="fill: u\72l(//a.test/x)"/>`), refuse: "style"},
		{name: "a moved base", svg: wrapped(`<g xml:base="https://a.test/"><use href="#c"/></g>`), refuse: "base"},
		{name: "another language's element", svg: wrapped(`<h:script xmlns:h="http://www.w3.org/1999/xhtml"/>`), refuse: "script"},
		{name: "an entity of its own", svg: `<!DOCTYPE svg [<!ENTITY x "y">]>` + wrapped(""), refuse: "DOCTYPE"},
		{name: "a style sheet instruction", svg: `<?xml-stylesheet href="https://a.test/x.css"?>` + wrapped(""), refuse: "xml-stylesheet"},
		{name: "not an svg", svg: "<html/>", refuse: "svg"},
		{name: "two roots", svg: wrapped("") + wrapped(""), refuse: "one svg"},
		{name: "not xml", svg: "<svg><path></svg>", refuse: "xml"},
		{name: "nothing", svg: "", refuse: "svg"},
		{name: "too large", svg: wrapped("<title>" + strings.Repeat("x", 8<<10) + "</title>"), refuse: "8192"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
