package jsonrpcwire

import (
	"encoding/json"
	"fmt"
	"strings"
)

const jsonrpcMaxDetail = 200

type JSONRPCCallError struct {
	Method  string
	Code    int
	Message string
	Detail  string
}

func (e *JSONRPCCallError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("jsonrpc: %s: %s (code %d)", e.Method, e.Message, e.Code)
	}
	return fmt.Sprintf("jsonrpc: %s: %s (code %d): %s", e.Method, e.Message, e.Code, e.Detail)
}

func JsonrpcErrorDetail(raw json.RawMessage) string {
	var data struct {
		Reason string   `json:"reason"`
		Fields []string `json:"fields"`
	}
	if json.Unmarshal(raw, &data) != nil {
		return ""
	}
	parts := []string{}
	if data.Reason != "" {
		parts = append(parts, data.Reason)
	}
	if len(data.Fields) > 0 {
		parts = append(parts, "fields: "+strings.Join(data.Fields, ", "))
	}
	return jsonrpcTruncate(strings.Join(parts, "; "), jsonrpcMaxDetail)
}

func jsonrpcTruncate(
	text string,
	limit int,
) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}
