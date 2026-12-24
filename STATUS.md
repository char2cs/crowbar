WORKING run1 (60m at 100ms, started 18:41 UTC)
2026-12-24 18:58 UTC
build fixed locally only (combiner.go duplicate declaration, uncommitted; ext-jc not yet BUILD FIXED).
Early (min 5 -> 15, forced GC): live heap 27.6 -> 30.9 MB, heap objects 85k -> 134k, RSS 140 -> 144 MB, goroutines 199 -> 178 (flat), fds flat ~90. Data dir grows ~5.4 MB/min.
no verdict yet; profiles due 19:12, 19:27.
