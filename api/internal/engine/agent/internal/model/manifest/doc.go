package manifest

import (
	"encoding/json"
	"time"
)

const updatedAtKey = "updatedAt"

type Doc struct {
	updatedAt time.Time
	root      any
}

func Parse(raw []byte) (
	doc Doc,
	ok bool,
) {
	if len(raw) == 0 {
		return Doc{}, false
	}
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return Doc{}, false
	}
	obj, isObject := root.(map[string]any)
	if !isObject {
		return Doc{}, false
	}
	stamp, _ := obj[updatedAtKey].(string)
	updatedAt, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		updatedAt = time.Time{}
	}
	return Doc{updatedAt: updatedAt, root: root}, true
}

func (d Doc) UpdatedAt() time.Time { return d.updatedAt }

func (d Doc) Root() any { return d.root }
