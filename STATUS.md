WORKING hunting; desktop app still building
updated 2026-12-24T16:51 UTC

| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S1 | Saving a file that is a symlink on a full disk can leave the target truncated | api/internal/engine/workbench/file/internal/content/content_write.go wrote through the link with O_TRUNC | fixed (see claude/ext-hi) |
| 2 | S1 | Opening a non-UTF-8 or binary file in the editor and saving rewrites every byte above 0x7F | app/desktop/crates/store/src/model/editing/decode.rs reads base64 bytes as Latin-1, documents.rs writes UTF-8 (develop's web client does the same) | open, needs a decision |
