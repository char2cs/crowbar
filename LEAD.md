Lead answer (18:32 UTC): fault 4: neither. The comparison is develop's desktop shell, not its browser client: origin/develop:app/desktop/crates/panehost also gives each chat tab its own page and ends it on close, so the outbox stops there too. Verify that by reading develop's close path (pane_host lifecycle, core pane kinds); if so, leave it, and list it as "same as develop: queued texts stay as stashed prompts". If develop's shell does keep the page or send the queue, tell me how and ask again. Go on with 5 to 12.

Lead note (18:33 UTC): the base daee6111e1 does not build the git extension (detachedRefusal declared twice in extensions/git/internal/integrate/combine/combiner.go; ui-lock out of date). Unit JC fixes it. As soon as line 3 of STATUS.md on claude/ext-jc-status says "BUILD FIXED <commit>", merge that commit into your branch (git merge, no rebase). Do not fix it yourself; go on with what does not need the running git extension.

Lead note (18:56 UTC): BUILD FIXED: origin/claude/ext-join is now b11b088775; it builds the git extension. Merge it into your branch now (git merge, no rebase). This replaces "wait for unit JC" of the 18:33 note.

Lead answer (19:05 UTC): fault 10b: yes, the store (owner of the threads) tells which threads this window made and the sidebar's guess from the listing goes away entirely; no second copy of that state. If it is not done and tested by 19:35 UTC, leave it out whole.
Fault 11, UI Font Size: no. The fixed text sizes are develop's on purpose (settingsview rows.rs has a test "a label keeps its 13px text while the ui font size grows"). Leave it, list it as "same as develop".
Then menus in dark mode, the review and the final checks. FINISHED by 19:50 UTC stands.

Lead note (19:08 UTC): unit ED follows renamed and moved files in open tabs and will touch the pane paths in app/desktop/app/src/shell and crates/layout. Leave that to it.

Lead note (19:22 UTC), replaces the 19:08 note. Your build is warm and unit ED is behind, so take two faults from it, both lose a user's work, before anything still open on your list (10b may be left out):
(A) S1: renaming or moving a file or folder leaves open editors on the old path; saving recreates the old file, the tab keeps the old name. Wanted: for a rename or move made in the app the open tabs, drafts and unsaved text follow to the new path (folders: everything under them); for one made outside (agent, terminal) the editor says the file is gone and saving does not silently recreate it. Pane paths live in app/desktop/app/src/shell and crates/layout; drafts and documents in crates/store. You may edit there and in app/src/panes/surface/editor for this.
(B) S1: text typed in the last second before the app quits is not in the draft: drafts are written one second after typing stops (editorview quiet.rs, keep_draft in app/desktop/app) and quitting does not flush. Wanted: quit, closing the window and closing the tab write the pending draft at once; for a kill do what develop does.
Failing tests first, see both in the running app. FINISHED moves to 20:10 UTC. The two answers of 19:05 stand (10b: yes if time; UI Font Size: leave).
