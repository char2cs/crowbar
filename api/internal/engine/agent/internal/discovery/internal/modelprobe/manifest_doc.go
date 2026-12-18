package modelprobe

import (
	"encoding/json"
	"time"
)

const updatedAtKey = "updatedAt"

type manifestDoc struct {
	updatedAt time.Time
	root      any
}

func ParseManifestDoc(raw []byte) (
	doc manifestDoc,
	ok bool,
) {
	if len(raw) == 0 {
		return manifestDoc{}, false
	}
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return manifestDoc{}, false
	}
	obj, isObject := root.(map[string]any)
	if !isObject {
		return manifestDoc{}, false
	}
	stamp, _ := scalarString(obj[updatedAtKey])
	updatedAt, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		updatedAt = time.Time{}
	}
	return manifestDoc{updatedAt: updatedAt, root: root}, true
}
