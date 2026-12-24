FINISHED c2425e3d6
2026-12-24T15:24:55Z

# DM-1 final report

Last commit on claude/ext-dm1: c2425e3d6. All six develop commits are contained (`git merge-base --is-ancestor 9b61273c31 HEAD` succeeds). origin/develop has not moved past 9b61273c31. LEAD.md notes 1-4 are done. No pull request.

First-parent commits: 01f4b96ab (#280), c40505911 (base 84215854cb), e13768611 (#281), 0c2216cb0 (#292), 961aecad5 (Cmd+S), 90cfe7107 (review fix), 9276f71c6 (base 204885cd93), f017924ca (lead 4.2), 886360d03 (#305), 3754575b9 (#307), c2425e3d6 (review fix, one test assertion).

## Checks

| check | result | commit |
|---|---|---|
| cargo fmt --all --check | pass | 3754575b9 |
| cargo check --locked --workspace (no features) | pass | 3754575b9 |
| cargo clippy --workspace --all-targets --all-features -D warnings | pass | 3754575b9 |
| cargo test --locked --workspace --all-features | pass: 5098 passed, 0 failed, 101 ignored | 3754575b9 |
| cargo doc -D warnings | pass | 3754575b9 |
| cargo machete, cargo deny check | pass | 3754575b9 |
| make wire-check, check-go-sources.sh, check-rust-rules.sh --self-test | pass | 3754575b9 |
| panes tsc, eslint, prettier, knip, lint:doctor (100/100), lint:baselines | pass | 3754575b9 (tsc/eslint/prettier/knip again at c2425e3d6) |
| panes test:coverage | pass: lines 94.94%, branches 86.95% | 3754575b9 (changed test file rerun at c2425e3d6) |
| panes build + bundle budget | pass: boot 564800 of 570000 B | 3754575b9 |
| extensions/git/ui typecheck, lint, knip, test | pass | 3754575b9 |
| rule checkers, rabbyte, check-cycles on changed crates and panes/src | same findings as the base, nothing new | 3754575b9 |
| aarch64-apple-darwin cross clippy (type check only, stub cc/ar) | pass | run by sub-agents during #305, not repeated on the final commit |

Base findings, not fixed: protocol/.../payload/slot_items.rs [table-driven]; single-file folders gradient/src/test_support, gradient/src/theme/preset, themepicker/src/palette/look; app/panes/src/lib only groups.

Not run: rust.yml "Real-infrastructure tests" and "GUI tests" (LEAD 2); anything on a Mac; the Go tests, lint and coverage of api/ and extensions/git (this unit changed no Go there, only api/scripts/merge-coverage.awk, checked on a synthetic profile); the GitHub workflows themselves (actionlint only reports the unknown label macos-26). Partly run: the ignored display tests of platform/webview passed under Xvfb after #281; panehost's `bootstrapped_pages_on_x11` FAILED under Xvfb at the streamed-block step (bootstrap.rs:163) and was not compared with the base.

## macOS-only files: compile and run these
platform: macos.rs, macos/corners.rs, macos/corners/{clip_shape,continuous_corner,shader_corners}.rs, corners/continuous_corners.patch, macos/runtime.rs, runtime/{main_thread,method_swap,process_exit}.rs, macos/window.rs, window/{haptic,frost,float_placer,appkit_parent,picture_in_picture}.rs, context_menu.rs, page_clip.rs, page_clip/picture/{clip_state,clip_mask}.rs, page_clip/press/{page_keys,page_press}.rs, tests/platform.rs, tests/support/*.
webview: backend/native/macos/appkit_platform.rs, surface/{lifecycle,view_capture}.rs, backend/native/page_reply.rs, tests/webview.rs.
app: shell/window/frame/window_corners.rs (macOS screenshot test not run). viewtabs: test_support.rs, the macOS tests of tab_bar/render.rs.
Check in the launch log that "shader source does not match the corner patch" does not appear. All 7 hunks matched gpui-pre-apple 0.3.14's shaders.metal by script; whether the swap takes effect only a Mac shows. No gpui source is copied beyond what develop's own patch holds; legal/NOTICE.md and the licence came along.

## Behaviour table (paths under app/desktop/app/src unless said; SV = shell/shell_view)

| behaviour | where now | test | where to look, what must be seen |
|---|---|---|---|
| #280 page closing mid-request does not abort | crates/webview backend/native/page_reply.rs, wry_builder.rs; platform macos/runtime/main_thread.rs | page_reply tests, tests/webview.rs (Mac) | Close a page while it loads: no crash |
| PiP: tab menu entry, own window, page moves without reload | SV/panel/.../strip_space/tab_menu.rs, SV/pips/{seating,pip.rs} | right_clicking_a_tab_offers_its_menu, a_floated_tab_leaves_the_strip | Right-click tab: "Picture-in-Picture" last; page moves to a new window |
| PiP window floats, not minimizable, min size | SV/pips/chrome/pip_options.rs | a_pip_window_* | Stays above other apps, cannot shrink to nothing |
| PiP chrome, traffic lights, Linux frame | pips/chrome/{pip_corner,pip_frame}.rs, window/pip_window.rs, shell/window/frame/traffic_lights.rs | corner and ring tests | No extra title bar; lights sit in the chat header |
| Close docks; closing the tab closes window; closing main window quits | pips/window, seating/pip_opening.rs, drive/commands/global/closing.rs, window/lifecycle/quitting.rs | closing_a_floating_window*, the_app_quits_when_its_main_window_closes | Red button returns the tab; closing main quits all |
| Thread sidebar (closed at first, Files + extension panels, chosen side) | crates/sidebar view/frame/display/scope.rs, crates/sidebarview, pips/seating | chat sidebar tests in sidebarview; a_floating_window_s_sidebar_opens_on_the_chosen_side | Sidebar shortcut in PiP: Files and panels, no thread list |
| Extension panel (git Changes) in a PiP sidebar, acting on that window | pips/display/pip_sync.rs, seating/pip_seat.rs | an_extension_panel_chosen_in_a_floating_sidebar, a_floating_panel_s_page_keeps_its_window | Pop out a git thread, choose Changes, click a file: opens in that window |
| Shortcuts, pane commands, focus, keys follow the window used | SV/drive/commands, drive/events/stream/pump.rs, pips/seating/pip_events.rs | a_shortcut_pressed, pip_events tests | Cmd+W, terminal, IDE toggle affect only that window |
| New tab / new thread from PiP opens in main | global/shell_commands/{main_seat,new_chats}.rs | a_new_tab_asked_for, a_new_chat_drafted_from_a_floating_window | Cmd+T in PiP: composer in main window, raised |
| Dialogs, menus, alerts over their own window; per-Space theme; swipe | pips/window/pip_layers.rs, panel/overlays/native_alert.rs, display/pip_theme.rs, spaces/theme/space_theme/tinting.rs, drive/hosts/swipe; crates/ui theme/themes | a_dialog_asked_for, pip_theme tests, swipe_feed/landing tests | Rename there: dialog there; PiP keeps its Space colours |
| Composer "send to PiP" (Cmd+Shift+Enter) | panes features/agent/composer, components/layout/draft/*; app composing.rs | draft-chat-pane.test, draft-start.test, a_composer_sent_to_picture_in_picture | Floats only after the thread exists; a refusal stays in the composer |
| Window header: room, drag, close button, grip in pages | panes entries/window/*; panehost context/window_header.rs; layoutview pane/title_room.rs | entries/window tests, title_room tests | Chat header leaves room for the lights and drags the window |
| Editor, terminal, settings follow their new window | editorview follow/window_follow.rs, terminalview window_follow.rs, settingsview | the follow tests named after each | Caret blinks, theme and focus right after popping out |
| X11/mac page reparent, PiP panel | platform linux/{page_parent,picture_in_picture*}.rs, macos/window/picture_in_picture.rs; webview host/window.rs | their tests, tests/support/{moving,page_moves}.rs | Floats follow onto every Space |
| #292 three Go shards with merged coverage, 92% floor, witbind filtered after the merge | .github/workflows/ci.yml, api/scripts/merge-coverage.awk | synthetic profile only | CI run |
| #292 three web shards with merged coverage; macOS slices built apart; caches; package job only on its inputs | ci.yml, desktop-build.yml, rust.yml, package.sh | shards+merge run locally (10427 tests) | CI run |
| #292 yanked crates: PR runs cargo deny bans/licenses/sources; advisories daily | rust.yml, rust-advisories.yml | none | CI run |
| Cmd/Ctrl+S leaves the draft alone | panes chat/keyboard/composer-keys.ts | composer-keys.test "leaves the draft and the key alone" | Type, press Cmd+S: text stays |
| Restore stash from the + menu | composer/attach/picker/composer-plus-button.tsx, chat/input/use-composer-draft.ts | composer-plus-button, agent-chat-view, use-composer-draft tests | + menu shows "Restore stash…" only when one exists |
| #305 continuous corners, concentric IDE radius | platform macos/corners, window_corners.rs, layoutview geometry/pane_frame.rs | Mac-only tests; a_card_inset_from_the_pane_rounds_concentrically | Squircle corners; IDE radius concentric with the pane |
| #305 header controls on button tokens; symmetric chat margins | panes chat-pane-header.tsx, action-chip.tsx, chat-header.css, transcript-layout.css | none (develop added none) | Muted chips in header; equal margins |
| #305 free theme colours | gradient dot_set/free.rs, themepicker | free.rs tests, in_free_mode_the_second_dot_is_dragged_on_its_own | Theme picker, free harmony: each dot drags alone |
| #305 composer shape in the same frame | panes composer/pill-shape.ts, agent-composer.tsx | pill-shape, agent-composer tests | No one-frame jump past one line |
| #305 IDE shell toggle keeps chat scroll | hooks/transcript/{row-anchor,use-transcript-anchor}.ts | their tests | Scroll up, toggle IDE: same paragraph stays |
| #305 rename from header; typing in empty thread follows caret | ShellPressed: panehost context/peer/broadcast.rs, app drive/events/input/window_keyboard.rs; inline-rename-input.tsx, keep-caret-in-view.ts | a_press_outside_the_page_tells_it_so, pane-client, keep-caret-in-view tests | Rename, click away: commits; long first message keeps caret visible |
| #305 every closed IDE tab reopens (also extension tabs) | panes/strip/ide/closed/*, shell_state/session/reopening.rs | a_closed_ide_tab_of_any_kind_comes_back, a_closed_extension_tab_* | Close terminal/browser/review, mod+shift+t |
| #305 reopened window tab goes last; last IDE tab keeps shell | crates/layout tab_commands.rs, group_edit.rs | a_closed_tab_is_restored_last, closing_the_last_editor_tab_leaves_the_editor_open | As named |
| #305 agent's browser tab selected; zoom on new browser tabs | agent_ops.rs, layout SurfacePane; panehost place | a_reused_browser_is_brought_back_to_the_front, a_browser_pane_opens_at_the_page_zoom_setting | As named |
| #305 PiP opens over the asking window | pips/chrome/pip_options.rs, window/window_spot.rs | pip_options, window_spot tests | Main on a second screen: PiP opens over it |
| #305 mod+shift+b new browser tab | keymap, settings keybindings | keymap table, ide_menu_view hint tests | Opens a tab; listed in Settings |
| #307 multiline composer in a chat that started blank | agent-composer.tsx useFieldBox | "takes its multiline shape in a chat that started as a blank document" | New thread, second message long: pill goes multiline |

## Dropped from develop (our side had removed it, or tidying only)
- Branch import (branchimport crate), repository import, review pane / OpenReview / review_viewed / reviewed files, SidebarGit, git status and ignore reload, changes panel, merge card, commit plans, repo/branch rows: extension-owned. The look of the review did not change in these commits.
- Stage composer (visible_composer, seat_composer, empty_stage) and its assertions in holes.rs; oobe SystemCheck screen.
- Tidying only, ours kept: moved test helpers and splits (taken_commands, new_thread stage/test_support, leaving, shell_press, theme_saving, close_others, activation.rs, store finishing.rs/frames.rs/once_dial/store_rig, editorview following/*, gesture/preview moves partly adopted).
- Develop tests not carried: tests of the removed features above; two activation tests identical to ours; breakpoints and background tests develop itself deleted (ours moved to windows.rs); ChatMarkdownEditor height and handle-geometry tests develop removed. keyboard tests in hosted_page replaced by develop's, as develop did.
- Develop tests adapted: names and paths, git extension panel instead of Mode::Changes, fixture inset 38.5/42.5 instead of 38.0/42.0 (the SDK test needs a JSON round trip), deadline kept in pump_until_save, "new drawing" menu marker -> "run a command".
- Our tests changed because develop changed behaviour: the stash shortcut tests are gone; our stashed-prompts keyboard tests now open the picker from the + menu.

## Reviewer findings
Review after #281: extension sidebar panel in a PiP window acted on the main window -> fixed in 90cfe7107 (failing tests first).
Final review: the fix holds for the clicked path; three low findings.
1. A panel request that arrives later (slow action, follow-up tab) still follows the window that has the keyboard, not the panel's window. NOT fixed: needs the calling pane carried through store outcomes.
2. Multi-host only: halt_page uses the panel window's host, follow_panel_status and show_extension_status the main window's, so a floating panel can get another host's status. NOT fixed: choosing a host per panel is a small design change.
3. An assertion lost in the Cmd+S merge -> restored (c2425e3d6).

## Fixes of mine beyond develop (please look)
- title_room.rs: a chatless lone page (extension folder view) gets the title row, else a popped-out window had no close button.
- draft-start.ts: with placement pip the pane moves only after create succeeds.
- agent-composer.tsx: multiline shape re-attaches when placement changes (develop fixes the same in #307).
- package.sh: bundle-git runs once before the parallel daemon builds (they raced); desktop-build.yml macos-shell got go-sources (check-go-sources.sh demands it); rust.yml package filter also lists extensions/git, api/Makefile, api/wit, bundled-extensions.lock, actions.
- ci.yml: kept ci.yml in the ios filter (develop removes it; removing it would loosen our triggers). app-flows added to ci-ok; build.sh falls back to shasum.

## Choices and open questions
- Store::run_extension_command acts on Follower::MAIN: an extension chord or page command from a thread window runs against the main window's thread. Develop has no equivalent. Should it take the follower?
- A sidebar panel has one webview per extension panel: when main and PiP both show git Changes, only the window with the keyboard draws it. A real fix needs per-window panel ids.
- Store outcomes (ShowPanel, RevealFolder) act on the window with the keyboard. While a theme is dragged, a sidebar panel's ground updates at release.
- A closed tab of a disabled extension is kept but not offered until declared again; an extension tab counts as open if its thread or folder already has one of that kind.
- Restore stash has no native-menu glyph, so it is not offered in the native plus sheet (as in develop).
- New #[expect(unsafe_code)] lines come with develop's macOS code (head has as many #[expect] as develop: 36); no other suppression added.
- The status heartbeat was stopped twice by its two-hour limit and restarted; status lines were still written at each step.
