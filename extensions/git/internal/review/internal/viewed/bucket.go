package viewed

import (
	"fmt"
	"hash/fnv"
)

const (
	buckets      = 64
	bucketFormat = "%02x"
)

func bucketOf(path string) string {
	sum := fnv.New32a()
	_, _ = sum.Write([]byte(path))
	return fmt.Sprintf(bucketFormat, sum.Sum32()%buckets)
}

func grouped(marks map[string]string) (byBucket map[string]map[string]string) {
	byBucket = map[string]map[string]string{}
	for path, signature := range marks {
		bucket := bucketOf(path)
		if byBucket[bucket] == nil {
			byBucket[bucket] = map[string]string{}
		}
		byBucket[bucket][path] = signature
	}
	return byBucket
}
