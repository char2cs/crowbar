package compilecache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type record struct {
	RuntimeVersion string `json:"runtime_version"`
	Size           int    `json:"size"`
	Digest         string `json:"digest"`
}

func newRecord(
	runtimeVersion string,
	code []byte,
) record {
	return record{
		RuntimeVersion: runtimeVersion,
		Size:           len(code),
		Digest:         digestOf(code),
	}
}

func decodeRecord(raw []byte) (
	rec record,
	err error,
) {
	err = json.Unmarshal(raw, &rec)
	return rec, err
}

func (r record) encode() (
	raw []byte,
	err error,
) {
	return json.Marshal(r)
}

func (r record) matches(
	runtimeVersion string,
	code []byte,
) bool {
	sameVersion := r.RuntimeVersion == runtimeVersion
	sameSize := r.Size == len(code)
	return sameVersion && sameSize && r.Digest == digestOf(code)
}

func digestOf(code []byte) string {
	sum := sha256.Sum256(code)
	return hex.EncodeToString(sum[:])
}
