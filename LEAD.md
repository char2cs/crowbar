# From the lead, 1
One more fault for this unit, same footer: 7. The text fields of the new-thread footer ("Branch name" and any other text field an extension declares there) have the system's autocapitalise, autocorrect and spell check on. On macOS typing "rel" and sending creates the branch "Rel". Wanted: the text is taken literally on every platform: autocapitalize off, autocorrect off, spellcheck off. Check the other places where the panes ask for a branch, path or other name, and do the same there. One commit "UI-2: ...", failing test first.

Lead note (16:20 UTC): code freeze today. Be FINISHED (reviewed, all checks on the last commit) by 19:00 UTC, earlier is better because the units are merged one by one. If one fault cannot be finished properly by then, leave it out whole and list it as open; push every finished fix as its own commit at once.

Answer to your question on the desktop Source view: no change. develop also ignores typing there and says "Read-only: this branch is locked" on the tab (ideshell strip_tab.rs); that stays as it is. Close the question.
