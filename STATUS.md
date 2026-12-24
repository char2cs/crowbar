WORKING run1 to 60m; FIRST ANSWER below
2026-12-24 19:12 UTC
FIRST ANSWER (30 of 60 min, 100ms pace): no leak of live Go heap. After forced GC: 27.6 MB (min 5), 31.5 (10), 30.9 (15), 28.6 (30); heap objects 85k, 136k, 134k, 94k.
14.7k threads created by min 31 (~475/min, so 10x the normal pace; about 4 h of normal-pace load).
Anonymous memory (includes non-Go): 88.4 MB (min 5) -> 92.5 (min 30). RSS 140.4 -> 144.7 MB. File-backed pages flat.
Disk does grow (~5.4 MB/min): bus.db log_facts, folder.db events, agents.db thread_tombstones.
Inference, not yet proven: the small RSS rise is Go runtime slack plus SQLite page caches filling (non-Go regions +2.4 MB).
No code changed. Profiles at 45 and 58 min still to come.
