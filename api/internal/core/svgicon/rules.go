package svgicon

import (
	"regexp"
	"sync"
)

type rules struct {
	elements            map[string]bool
	textOnly            map[string]bool
	attributes          map[string]bool
	transformAttributes map[string]bool
	colorFunctions      map[string]bool
	transformFunctions  map[string]bool
	sameDocumentRef     *regexp.Regexp
	cssFunction         *regexp.Regexp
	sameDocumentURL     *regexp.Regexp
}

var loadRules = sync.OnceValue(buildRules)

func buildRules() *rules {
	return &rules{
		elements: set(
			"svg", "g", "path", "circle", "ellipse", "rect", "line", "polyline", "polygon",
			"defs", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "title", "desc",
		),
		textOnly: set("title", "desc"),
		attributes: set(
			"d", "fill", "fill-opacity", "fill-rule", "stroke", "viewBox", "width", "height",
			"transform", "opacity", "offset", "stop-color", "stop-opacity", "points",
			"cx", "cy", "r", "rx", "ry", "x", "y", "x1", "x2", "y1", "y2", "fx", "fy",
			"clip-path", "clip-rule", "mask", "id", "class", "style", "href",
			"gradientUnits", "gradientTransform", "spreadMethod",
		),
		transformAttributes: set("transform", "gradientTransform"),
		colorFunctions:      set("rgb", "rgba", "hsl", "hsla"),
		transformFunctions:  set("matrix", "translate", "scale", "rotate", "skewX", "skewY"),
		sameDocumentRef:     regexp.MustCompile(`^#[A-Za-z_][\w.:-]*$`),
		cssFunction:         regexp.MustCompile(`([A-Za-z-]*)\s*\(`),
		sameDocumentURL:     regexp.MustCompile(`^url\(\s*(['"]?)#[A-Za-z_][\w.:-]*['"]?\s*\)`),
	}
}
