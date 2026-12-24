# From the lead, 1

The base branch claude/ext-dm1-base moved by one small commit (84215854cb). Merge it into claude/ext-dm1 once, now if commit 2 is not started, else right after it: `git fetch origin; git merge origin/claude/ext-dm1-base`.
It moves the pure colour functions of app/desktop/app/src/shell/shell_view/panel/navigation/spaces/theme/space_theme.rs into space_theme/tinting.rs, the same split and file name develop's commit 2 has. Carry develop's changes to those functions there.

# From the lead, 2

Checks for this unit are smaller now. Do not run the whole-UI end-to-end suites: skip the rust.yml steps "Real-infrastructure tests" and "GUI tests (Linux, ...)". Everything else stays: fmt, `cargo check` without features, clippy, the unit tests of the workspace, machete, deny, all app/panes checks, the rule checks, `make wire-check`.
How things look is checked by the lead on a Mac after you finish. For that, the final report's behaviour table needs one more column for every change a user can see: where to look and what must be seen.
