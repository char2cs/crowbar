FINISHED 18fe18765
2026-12-24T19:37Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 non-UTF-8 rewrite | bytes read as Latin-1, saved as UTF-8 | dbb32067c, eb050ad2f | store editing/documents.rs | fixed | open a Latin-1 file: read-only, reason shown after the path |
| 2 autosave over newer disk | autosave wrote without reading the file | eb050ad2f | save/write/saving.rs | fixed | autosave on, change the file outside while typing: one conflict notice, no write |
| 5 raw refusal in locked workspace | save sent although the chat is locked | eb050ad2f | save/write/saving.rs | fixed | Cmd+S in a locked workspace |
| 4 File not found stays | only a full sync retried | eb050ad2f | save/write/disk.rs | fixed for created/modified events; a rename back still needs a sync | delete an open file, create it again |
| 8 keyboard stays in old web view | a hidden page kept the X keyboard | 8c5ce2ecc | webview gtk_state.rs | fixed in the Linux web view; not reproduced in the app | send, new thread, type at once |
| 7 image paste on Linux | paste event has no image data | none (fc513f8bd reverted by 18fe18765) | - | left out: needs app/panes | - |
| 6 theme picker cut off | not investigated | - | - | open | - |
| 3 rename, quit draft | - | - | - | handed to unit SH by the lead; no code of mine for them | - |
| row 19 (CRLF dirty mark) | - | - | - | not done | - |

ext-join c9ed74281 already holds all the commits above, the revert included.

Checks on 18fe18765
- cargo fmt --all --check: pass
- cargo clippy --locked --workspace --all-targets --all-features -D warnings: pass
- cargo test --locked --workspace --all-features: 5168 passed, 0 failed, 101 ignored
- GUI step (-- --ignored, Xvfb + openbox): 101 passed, 0 failed (a first try under xfwm4 hung in platform's picture_in_picture test, unchanged by this unit)
- cargo machete: pass
- check-rust-rules.sh, rabbyte comments and folders, check-cycles.py on editor, editorview, webview, store, app: 0 findings
- Real app under Xvfb: NOT run for any fault. Faults are shown by tests only.

How the fixes differ from the ask
- Fault 1: the reason is a chip in the editor toolbar. The tab's read-only mark comes from panes/surface/content (SH): it would need the document's notice().
- Faults 1 (editor side), 2, 4, 5 share commit eb050ad2f.
- Tests added after review (draft over a non-UTF-8 file, autosave read error) were not seen red first.

Review (separate Sonnet agent, two passes)
- Fixed: draft discarded when its file became non-UTF-8; silent autosave when the read fails; autosave flag in the disk_missing mark; in-flight writes of other panes on the same document; autosave read error counted as the end of a write.
- Open: an autosave read is dropped if its pane closes (the other pane saves at its next pause); two writes in flight can land out of order (as before); a read-only non-UTF-8 tab stays read-only after the file is converted, until reopened.

Open limits
- The daemon has no conditional write, so a change between autosave's read and its write (milliseconds) is still overwritten.
- A manual save of unsaved text over a deleted file recreates it (fault 3's area); over a file turned non-UTF-8 it overwrites it.

Fault 7, for whoever takes it
- WebKitGTK here: the paste event has no items and no files for an image, with the clipboard setting on or off. navigator.clipboard.read() during Ctrl+V returns image/png either way; without a user gesture it is refused either way.
- So: in app/panes, on a paste with empty clipboard data, call readClipboardImages(). Why "Paste image" fails in the app is not yet known.
