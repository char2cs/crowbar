# From the lead, 1

The base branch claude/ext-dm1-base moved by one small commit (84215854cb). Merge it into claude/ext-dm1 once, now if commit 2 is not started, else right after it: `git fetch origin; git merge origin/claude/ext-dm1-base`.
It moves the pure colour functions of app/desktop/app/src/shell/shell_view/panel/navigation/spaces/theme/space_theme.rs into space_theme/tinting.rs, the same split and file name develop's commit 2 has. Carry develop's changes to those functions there.

# From the lead, 2

Checks for this unit are smaller now. Do not run the whole-UI end-to-end suites: skip the rust.yml steps "Real-infrastructure tests" and "GUI tests (Linux, ...)". Everything else stays: fmt, `cargo check` without features, clippy, the unit tests of the workspace, machete, deny, all app/panes checks, the rule checks, `make wire-check`.
How things look is checked by the lead on a Mac after you finish. For that, the final report's behaviour table needs one more column for every change a user can see: where to look and what must be seen.

# From the lead, 3

The base branch claude/ext-dm1-base moved to 204885cd93 (Branch review fixes in extensions/git, a `font-heading` theme token in pane_theme.rs and theme-tokens.ts, Instrument Serif in app/panes/sdk-package). Merge it into claude/ext-dm1 right after commit 2 is committed and before you start commit 3: `git fetch origin; git merge origin/claude/ext-dm1-base`.
After the merge, if anything under app/panes/src/sdk or app/panes/sdk-package differs from the base, run `make -C app pane-sdk` and then `make -C extensions/git ui-lock`, and commit the changed extensions/git/ui/bun.lock with it. Never resolve that lock file by hand.
Where a develop commit changes the look of the review (app/panes/src/features/git/components on develop), carry it to extensions/git/ui/src/review and review.css. The review there already follows develop's values up to develop's merge base.

# From the lead, 4

1. If note 3 is not done yet (merge origin/claude/ext-dm1-base at 204885cd93), do it now, before the next develop commit.
2. Commit 3 left two small things; do them in one commit of their own after that merge: (a) `app-flows` is missing from the `needs` list of `ci-ok` in .github/workflows/ci.yml, add it; (b) app/panes/sdk-package/build.sh calls `sha256sum`, which macOS lacks: fall back to `shasum -a 256`, the way the other scripts in the repository do.
3. The three commits left are small. Resolve their areas side by side with sub-agents, and run the independent checks at the same time instead of one after the other. Every check still runs.
4. Push after each commit, as so far.
