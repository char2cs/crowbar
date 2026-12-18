package runtime

func (runtime *Engine) CacheEntries() (
	count int,
	err error,
) {
	return runtime.cache.Entries()
}
