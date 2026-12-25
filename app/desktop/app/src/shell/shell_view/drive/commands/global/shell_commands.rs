use chord::{Keystroke, Modifier, Modifiers, PhysicalKey};
use gpui::{App, Context, KeyDownEvent, Window};
use keymap::ShellCommand;
use layout::Command;
use sidebar::{Mode, Sink as _, SpaceList as _};

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

mod dialogs;
mod main_seat;
mod new_chat_event;
mod new_chats;
use crate::panes::strip::tracking::focus::group_focus;
use crate::shell::shell_view::drive::commands::create::project_slot::project_at;
use crate::shell::shell_view::drive::commands::global::navigation::direction::Direction;
use crate::shell::shell_view::drive::commands::global::navigation::focus_neighbour::focus_neighbour;

const UNIT_EXTENT: f32 = 1000.0;
const PRIMARY_IS_COMMAND: bool = cfg!(target_os = "macos");
const RELATIVE_BOUNDS: layout::Rect = layout::Rect {
    x: 0.0,
    y: 0.0,
    width: UNIT_EXTENT,
    height: UNIT_EXTENT,
};

impl ShellView {
    pub(crate) fn on_key_down(
        &mut self,
        event: &KeyDownEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.keystroke.key == "escape" && self.escape_pane_modal(cx) {
            return cx.stop_propagation();
        }
        if holds_unnamed_modifier(event.keystroke.modifiers) {
            return;
        }
        let stroke = heard(&event.keystroke, cx);
        if let Some(command) = self.keymap.resolve(&stroke) {
            cx.stop_propagation();
            return self.run_shell_command(command, window, cx);
        }
        if let Some(command) = self.keymap.resolve_extension(&stroke).cloned() {
            cx.stop_propagation();
            return self.run_extension_command(&command, cx);
        }
        self.on_unbound_key(&stroke, window, cx);
    }

    pub(crate) fn perform_command(
        &mut self,
        command: ShellCommand,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let held = self.sent_to_main(command, window) || self.behind_gate(command, cx);
        if held || self.take_for_new_thread(command, window, cx) {
            return;
        }
        let seat = self.seat_of_window(window);
        match command {
            ShellCommand::ToggleEditor => self.toggle_editor(seat, cx),
            ShellCommand::ToggleSidebar => {
                self.sidebar_of(seat)
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            },
            ShellCommand::SidebarChats => self.set_sidebar_mode((seat, Mode::Chats), cx),
            ShellCommand::SidebarFiles => self.set_sidebar_mode((seat, Mode::Files), cx),
            ShellCommand::CloseTab => self.close_focused(seat, window, cx),
            ShellCommand::ReopenClosedTab => self.reopen_closed_tab(cx),
            ShellCommand::NewTerminal => self.new_terminal(window, cx),
            ShellCommand::NewBrowser => self.new_browser(seat, cx),
            ShellCommand::NewFile => self.new_file(seat, cx),
            ShellCommand::OpenFile => self.open_file_from_disk(window, cx),
            ShellCommand::ToggleConsole => self.toggle_console(seat, cx),
            ShellCommand::OpenLog => self.open_log(),
            ShellCommand::ExportDiagnostics => self.export_diagnostics(),
            ShellCommand::NewTab => self.new_tab(window, cx),
            ShellCommand::DismissNewThread => self.dismiss_modal(window, cx),
            ShellCommand::NewChat => self.new_chat((seat, window), cx),
            ShellCommand::NewChatTerminal => self.new_terminal_chat((seat, window), cx),
            ShellCommand::FocusPaneLeft => self.focus_towards((seat, Direction::Left), cx),
            ShellCommand::FocusPaneRight => self.focus_towards((seat, Direction::Right), cx),
            ShellCommand::FocusPaneUp => self.focus_towards((seat, Direction::Up), cx),
            ShellCommand::FocusPaneDown => self.focus_towards((seat, Direction::Down), cx),
            ShellCommand::PickElement => self.pick_in_focused(seat, cx),
            ShellCommand::SaveAll => self.request_saves(&self.state.dirty().all()),
            ShellCommand::ZoomChatIn | ShellCommand::ZoomChatOut | ShellCommand::ZoomChatReset => {
                self.state.zoom_chat(command);
            },
        }
    }

    pub(crate) fn switch_project_on(
        &self,
        stroke: &Keystroke,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(slot) = keymap::project_slot_of_stroke(stroke) else {
            return;
        };
        cx.stop_propagation();
        self.select_project(slot, cx);
    }

    pub(crate) fn select_project(
        &self,
        slot: u8,
        cx: &App,
    ) {
        if self.gated(cx) {
            return;
        }
        let view = self.data.view(store::Follower::MAIN);
        let projects = view.projects();
        let Some(project) = project_at(&projects, slot) else {
            return;
        };
        if let Err(error) = self
            .data
            .commands(store::Follower::MAIN)
            .dispatch(sidebar::Command::SelectProject(project.id.clone()))
        {
            tracing::warn!(%error, "the project switch was refused");
        }
    }

    fn focus_towards(
        &mut self,
        (seat, direction): (Seat, Direction),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.state.showing_in(seat) else {
            return;
        };
        let Some(from) = tab.focused() else {
            return;
        };
        let slots = tab.layout(RELATIVE_BOUNDS);
        if let Some(pane) = focus_neighbour(&slots, from, direction) {
            self.state.apply(vec![Command::FocusPane { pane }]);
            self.refresh(cx);
        }
    }

    fn set_sidebar_mode(
        &mut self,
        (seat, mode): (Seat, Mode),
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar_of(seat)
            .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
    }

    fn close_focused(
        &mut self,
        seat: Seat,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let view = self.layout_of(seat).read(cx);
        let closing = self
            .state
            .showing_in(seat)
            .and_then(|tab| group_focus::close_command(tab, |pane| view.ide_shown(pane)));
        let held = self.pane_holding_keyboard(seat, window, cx);
        if let Some(command) = closing {
            self.apply_guarded(vec![command], cx);
        }
        self.hand_on_if_closed(held, window, cx);
    }
}

fn heard(
    stroke: &gpui::Keystroke,
    cx: &App,
) -> Keystroke {
    keystroke_of(stroke, physical_of(stroke, cx))
}

#[cfg(target_os = "linux")]
fn physical_of(
    stroke: &gpui::Keystroke,
    cx: &App,
) -> Option<PhysicalKey> {
    crate::system::adapters::storage::key_places::of(stroke, modifiers_of(stroke.modifiers), cx)
}

#[cfg(not(target_os = "linux"))]
fn physical_of(
    _stroke: &gpui::Keystroke,
    _cx: &App,
) -> Option<PhysicalKey> {
    None
}

fn keystroke_of(
    stroke: &gpui::Keystroke,
    physical: Option<PhysicalKey>,
) -> Keystroke {
    Keystroke {
        modifiers: modifiers_of(stroke.modifiers),
        key: stroke.key.clone(),
        physical,
    }
}

fn holds_unnamed_modifier(modifiers: gpui::Modifiers) -> bool {
    if PRIMARY_IS_COMMAND {
        return modifiers.control;
    }
    modifiers.platform
}

fn modifiers_of(modifiers: gpui::Modifiers) -> Modifiers {
    let primary =
        (PRIMARY_IS_COMMAND && modifiers.platform) || (!PRIMARY_IS_COMMAND && modifiers.control);
    let held = [
        (primary, Modifier::Primary),
        (modifiers.shift, Modifier::Shift),
        (modifiers.alt, Modifier::Alt),
    ];
    held.into_iter()
        .filter(|(down, _)| *down)
        .map(|(_, modifier)| modifier)
        .collect()
}

#[cfg(test)]
mod tests {

    use gpui::{Entity, TestAppContext};
    use protocol::PaneId;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::shell::shell_view::test_support::review_command;
    use crate::shell::shell_view::test_support::{Opened, open_shell, open_started_shell};
    use crate::shell::shell_view::test_support::{keys_of, panes_of, run, with_terminal};
    use crate::system::test_support::GIT_REVIEW;

    const MODE_CASES: [(ShellCommand, bool); 2] = [
        (ShellCommand::SidebarChats, false),
        (ShellCommand::SidebarFiles, true),
    ];

    fn press_mode_with_the_overview_open(
        command: ShellCommand,
        cx: &mut TestAppContext,
    ) -> bool {
        let mut opened = open_shell(cx);
        opened.window.run_until_parked();
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let button = opened.window.debug_bounds("space-button").expect("shown");
        let nowhere = gpui::Modifiers::none();
        opened.window.simulate_click(button.center(), nowhere);
        let found = opened.window.debug_bounds("space-search");
        assert!(found.is_some(), "open");
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(command, window, cx);
        });
        opened.window.run_until_parked();
        opened.window.debug_bounds("space-search").is_some()
    }

    #[gpui::test]
    fn a_usable_mode_shortcut_closes_the_overview(cx: &mut TestAppContext) {
        for (command, listed) in MODE_CASES {
            let shown = press_mode_with_the_overview_open(command, &mut *cx);
            assert_eq!(shown, listed, "{command:?}");
        }
    }

    #[gpui::test]
    fn the_pane_stage_gives_the_rail_its_width_and_stays_in_the_window(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened.window.run_until_parked();
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let stage = |opened: &mut Opened| {
            let found = opened.window.debug_bounds("workspace-stage");
            found.expect("shown")
        };
        let before = stage(&mut opened);
        let button = opened.window.debug_bounds("space-button").expect("shown");
        let nowhere = gpui::Modifiers::none();
        opened.window.simulate_click(button.center(), nowhere);
        opened.window.run_until_parked();
        let after = stage(&mut opened);
        assert_eq!(after.origin.x - before.origin.x, gpui::px(110.0));
        assert_eq!(after.right(), before.right(), "nothing leaves the window");
        assert_eq!(after.size.height, before.size.height);
        assert_eq!(after.origin.y, before.origin.y);
    }

    #[gpui::test]
    fn an_extension_commands_chord_runs_it_where_the_shell_hears_the_key(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let command = keymap::ExtensionCommand {
            chord: "mod+shift+g".to_owned(),
            ..review_command()
        };
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.keymap = keymap::Keymap::with_extensions([("x", "y")], &[command]);
        });
        opened.window.simulate_keystrokes("secondary-shift-g");
        opened.window.run_until_parked();
        let reviews = shell.read_with(&opened.window, |shell, _| panes_of(shell, GIT_REVIEW));
        assert_eq!(reviews.len(), 1, "the review opened by its chord");
    }

    fn startup_of(
        shell: &ShellView,
        _: &App,
    ) -> Entity<startup::View> {
        shell.startup.clone()
    }

    fn halt(opened: &mut Opened) {
        let halted = startup::Input::Halted(startup::HaltReport::new("disk full"));
        let gate = opened.shell.read_with(&opened.window, startup_of);
        gate.update(&mut opened.window, |gate, cx| gate.apply(halted, cx));
        opened.window.run_until_parked();
    }

    fn stage_first_run_view(
        shell: &mut ShellView,
        _: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        shell.stage_first_run(cx);
    }

    fn raise_first_run(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, stage_first_run_view);
        opened.window.run_until_parked();
    }

    type Gate = fn(&mut Opened);

    fn panes(opened: &Opened) -> usize {
        opened.shell.read_with(&opened.window, |shell, _| {
            let tabs = shell.state.layout().tabs().iter();
            tabs.map(|tab| tab.pane_ids().len()).sum()
        })
    }

    fn panes_after_the_shortcuts_behind(
        gate: Option<Gate>,
        cx: &mut TestAppContext,
    ) -> (usize, usize) {
        let mut opened = open_started_shell(cx);
        let before = panes(&opened);
        if let Some(gate) = gate {
            gate(&mut opened);
        }
        let keys = keys_of(ShellCommand::NewTerminal);
        opened.window.simulate_keystrokes(&keys);
        opened.window.run_until_parked();
        run(&mut opened, ShellCommand::NewBrowser);
        (before, panes(&opened))
    }

    #[gpui::test]
    fn no_shortcut_reaches_the_shell_behind_a_gate(cx: &mut TestAppContext) {
        const GATES: [(Option<Gate>, usize); 3] =
            [(None, 2), (Some(halt), 0), (Some(raise_first_run), 0)];
        for (gate, added) in GATES {
            let (before, after) = panes_after_the_shortcuts_behind(gate, &mut *cx);
            assert_eq!(after - before, added);
        }
    }

    fn native_os() -> gpui::OperatingSystem {
        if cfg!(target_os = "macos") {
            return gpui::OperatingSystem::Mac;
        }
        gpui::OperatingSystem::Linux
    }

    fn ide_open(
        opened: &Opened,
        tab_pane: &PaneId,
    ) -> bool {
        opened.shell.read_with(&opened.window, |shell, _| {
            let tab = shell.state.layout().tab_of(tab_pane);
            let group = tab.and_then(|tab| tab.group_of(tab_pane));
            group.is_some_and(layout::PaneGroup::editor_open)
        })
    }

    fn ide_open_after(
        opened: &mut Opened,
        (keys, tab_pane): (&str, &PaneId),
    ) -> bool {
        opened.window.simulate_keystrokes(keys);
        opened.window.run_until_parked();
        ide_open(opened, tab_pane)
    }

    #[gpui::test]
    fn the_ide_toggle_chord_closes_and_reopens_the_ide_from_a_focused_editor(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        run(&mut opened, ShellCommand::NewFile);
        let editor = opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, EDITOR).remove(0));
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.source.native().focus(&editor, window, cx);
        });
        opened.window.run_until_parked();
        let keys = keys_of(ShellCommand::ToggleEditor);
        assert!(ide_open(&opened, &editor));
        assert!(!ide_open_after(&mut opened, (&keys, &editor)), "closed");
        assert!(ide_open_after(&mut opened, (&keys, &editor)), "reopened");
    }

    #[gpui::test]
    fn a_terminal_passes_on_the_command_key_and_keeps_control_slash(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        assert!(ide_open_after(&mut opened, ("ctrl-/", &terminal)), "typed");
        let keys = keys_of(ShellCommand::ToggleEditor);
        let kept = !PRIMARY_IS_COMMAND;
        assert_eq!(ide_open_after(&mut opened, (&keys, &terminal)), kept);
    }

    fn chat_zoom_after(
        opened: &mut Opened,
        keys: &str,
    ) -> u16 {
        opened.window.simulate_keystrokes(keys);
        opened.window.run_until_parked();
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.host().chat_zoom())
    }

    #[gpui::test]
    fn the_chats_zoom_only_when_the_focused_content_leaves_the_chord(cx: &mut TestAppContext) {
        let zoom_in = keys_of(ShellCommand::ZoomChatIn);
        let (mut opened, _) = with_terminal(cx);
        assert_eq!(
            chat_zoom_after(&mut opened, &zoom_in),
            100,
            "the terminal's"
        );
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.focus.focus(window, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(chat_zoom_after(&mut opened, &zoom_in), 110, "left over");
    }

    #[test]
    fn a_digit_key_typing_a_symbol_under_shift_still_selects_its_project() {
        let typed = gpui::Keystroke::parse_with_os("secondary-@", native_os()).unwrap();
        let held = gpui::Keystroke::parse_with_os("secondary-shift-2", native_os()).unwrap();
        let physical = PhysicalKey {
            code: held.key,
            modifiers: modifiers_of(held.modifiers),
        };
        assert_eq!(
            keymap::project_slot_of_stroke(&keystroke_of(&typed, Some(physical))),
            Some(2)
        );
    }

    #[test]
    fn a_typed_key_becomes_a_chord() {
        let stroke = gpui::Keystroke::parse_with_os("secondary-shift-t", native_os()).unwrap();
        assert_eq!(
            keystroke_of(&stroke, None).chord().as_deref(),
            Some("mod+shift+t")
        );
    }
}
