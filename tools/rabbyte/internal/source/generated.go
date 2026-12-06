package source

import (
	"bytes"
	"strings"
)

const (
	generatedPrefix = "// Code generated "
	generatedSuffix = " DO NOT EDIT."
	packageClause   = "package "
)

func IsGenerated(src []byte) bool {
	for line := range bytes.Lines(src) {
		trimmed := strings.TrimSpace(string(line))
		if strings.HasPrefix(trimmed, packageClause) {
			return false
		}
		if isGeneratedHeader(trimmed) {
			return true
		}
	}
	return false
}

func isGeneratedHeader(line string) bool {
	return strings.HasPrefix(line, generatedPrefix) && strings.HasSuffix(line, generatedSuffix)
}
