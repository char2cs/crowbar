Lead note (18:33 UTC): the base daee6111e1 does not build the git extension (detachedRefusal declared twice in extensions/git/internal/integrate/combine/combiner.go; ui-lock out of date). Unit JC fixes it. As soon as line 3 of STATUS.md on claude/ext-jc-status says "BUILD FIXED <commit>", merge that commit into your branch (git merge, no rebase). Do not fix it yourself; go on with what does not need the running git extension.

Lead note (18:40 UTC): from GitHub's check `tools/scripts/check-standards.sh --changed origin/develop` (rule 17, the app knows no git names). Take these before the hunt, one commit:
(1) components/sidebar/row/sidebar-row.tsx and features/tabs/components/chip/action-chip.tsx each hold the same table from icon name to phosphor icon (and look for a third, e.g. the choice list in the new-thread footer). Make one owner of that table and let all use it. The allowlist tools/rabbyte/nogit-allowlist.txt has two entries for features/tabs/components/action-chip.tsx, a path that no longer exists: point those two at the new owner. The list must not get longer than it is now.
(2) useThreadBranch in features/window/lib/thread-branch.ts (used in use-native-files.ts and its test): a name without git words, file name included.
(3) `dropBranch` in extension-dialog.test.tsx:120,133 is only a fixture value: use a neutral key.
Then run the whole script; findings under app/desktop/crates/gradient and themepicker are not yours. Report what else it finds under app/panes.

Lead note (18:56 UTC): BUILD FIXED: origin/claude/ext-join is now b11b088775; it builds the git extension. Merge it into your branch now (git merge, no rebase). This replaces "wait for unit JC" of the 18:33 note.
