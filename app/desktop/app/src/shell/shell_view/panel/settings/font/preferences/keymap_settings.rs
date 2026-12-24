use chord::Keystroke;
use gpui::{App, Context, Window};
use keymap::{ContextualCommand, ExtensionCommand, Keymap};
use settings::{
    Change, Follow as _, KEYBINDING_OVERRIDES, KEYBINDING_PRESET, Key, Read as _, Value,
    preset_overrides,
};

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::logged;
use crate::shell::shell_view::ShellView;

fn keymap_for(
    (stored, preset): (Option<&Value>, Option<&Value>),
    commands: &[ExtensionCommand],
) -> Keymap {
    let mut bound = preset_overrides(preset.and_then(Value::as_text).unwrap_or_default());
    if let Some(Value::Map(overrides)) = stored {
        bound.extend(overrides.clone());
    }
    Keymap::with_extensions(bound.iter(), commands)
}

fn notify_when_overrides_move(
    requests: &async_channel::Sender<ShellRequest>,
    change: &Change,
) {
    let moved = matches!(
        change,
        Change::Setting(key, _) if key.as_str() == KEYBINDING_OVERRIDES || key.as_str() == KEYBINDING_PRESET
    );
    if moved && requests.try_send(ShellRequest::KeymapChanged).is_err() {
        logged::emit(
            &crate::shell::shell_view::panel::settings::pane::change_unseen_event::ChangeUnseenEvent::Keybinding,
        );
    }
}

impl ShellView {
    pub(crate) fn watch_keymap(&mut self) {
        let Some(backend) = self.settings_backend() else {
            return;
        };
        let requests = self.requests.clone();
        self.watches.keymap = Some(backend.subscribe(std::rc::Rc::new(move |change: &Change| {
            notify_when_overrides_move(&requests, change);
        })));
        self.reload_keymap();
    }

    fn reload_keymap(&mut self) {
        self.keymap = self.built_keymap();
    }

    pub(crate) fn request_keymap_when_extension_commands_moved(&self) {
        if self.built_keymap() == self.keymap {
            return;
        }
        if self.requests.try_send(ShellRequest::KeymapChanged).is_err() {
            logged::emit(&crate::shell::shell_view::panel::settings::pane::change_unseen_event::ChangeUnseenEvent::Keybinding);
        }
    }

    fn built_keymap(&self) -> Keymap {
        let backend = self.settings_backend();
        let stored = backend
            .as_ref()
            .and_then(|backend| backend.get(&Key::new(KEYBINDING_OVERRIDES)));
        let preset = backend
            .as_ref()
            .and_then(|backend| backend.get(&Key::new(KEYBINDING_PRESET)));
        keymap_for(
            (stored.as_ref(), preset.as_ref()),
            &self.data.extension_commands(),
        )
    }

    fn live_contextual(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<ContextualCommand> {
        let seat = self.seat_of_window(window);
        let drawer = self.sidebar_of(seat).read(cx).is_drawer_open(window);
        [
            (ContextualCommand::DismissDrawer, drawer),
            (ContextualCommand::Search, !self.modal_open(cx)),
        ]
        .into_iter()
        .filter_map(|(command, live)| live.then_some(command))
        .collect()
    }

    pub(crate) fn forward_bindings(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        if self.seat_of_window(window) != self.state.seat() {
            return;
        }
        let live = self.live_contextual(window, cx);
        self.state.set_keybindings(self.keymap.forwarded(&live));
    }

    pub(crate) fn run_contextual(
        &mut self,
        command: ContextualCommand,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.gated(cx) || !self.live_contextual(window, cx).contains(&command) {
            return;
        }
        let sidebar = self.sidebar_of(self.seat_of_window(window)).clone();
        match command {
            ContextualCommand::DismissDrawer => {
                sidebar.update(cx, sidebarview::Sidebar::dismiss_drawer);
            },
            ContextualCommand::Search => {
                sidebar.update(cx, |sidebar, cx| sidebar.search(window, cx));
            },
        }
    }

    pub(crate) fn on_unbound_key(
        &mut self,
        stroke: &Keystroke,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(command) = ContextualCommand::of_stroke(stroke) else {
            return self.switch_project_on(stroke, cx);
        };
        if self.live_contextual(window, cx).contains(&command) {
            cx.stop_propagation();
            self.run_contextual(command, window, cx);
        }
    }

    pub(crate) fn on_keymap_changed(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.reload_keymap();
        self.forward_bindings(window, cx);
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeMap;

    use chord::{Keystroke, Modifier};
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use settings::Write as _;

    use super::*;
    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{
        Opened, keys_of, open_started_shell, register_chat, with_terminal,
    };

    fn press(chord_key: &str) -> Keystroke {
        Keystroke {
            modifiers: [Modifier::Primary].into_iter().collect(),
            key: chord_key.to_owned(),
            physical: None,
        }
    }

    #[test]
    fn stored_overrides_rebind_commands() {
        let stored = Value::Map(BTreeMap::from([(
            "tabs.new".to_owned(),
            "mod+k".to_owned(),
        )]));
        let keymap = keymap_for((Some(&stored), None), &[]);
        assert_eq!(keymap.resolve(&press("k")), Some(ShellCommand::NewTab));
        assert_eq!(keymap.resolve(&press("t")), None);
    }

    #[test]
    fn the_compact_preset_moves_reopen_and_an_override_beats_it() {
        let compact = Value::Text("compact".to_owned());
        let own = Value::Map(BTreeMap::from([(
            "tabs.reopenClosed".to_owned(),
            "mod+shift+k".to_owned(),
        )]));
        let cases = [
            (None, "r", Some(ShellCommand::ReopenClosedTab)),
            (Some(&own), "k", Some(ShellCommand::ReopenClosedTab)),
            (Some(&own), "r", None),
        ];
        for (stored, key, expected) in cases {
            let mut stroke = press(key);
            stroke.modifiers = [Modifier::Primary, Modifier::Shift].into_iter().collect();
            assert_eq!(
                keymap_for((stored, Some(&compact)), &[]).resolve(&stroke),
                expected,
                "{key}"
            );
        }
    }

    #[gpui::test]
    fn an_open_ide_menu_redraws_its_hints_when_a_chord_is_unbound(cx: &mut TestAppContext) {
        let (mut opened, _) = with_terminal(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.show_ide_menu(crate::shell::shell_state::seat::Seat::Main, cx);
        });
        opened.window.run_until_parked();
        let hint = |opened: &mut Opened| {
            let hint = opened.window.debug_bounds("ide-menu-hint-Terminal");
            hint.is_some()
        };
        assert!(hint(&mut opened), "the default chord is hinted");
        let unbound = BTreeMap::from([("tabs.newTerminal".to_owned(), String::new())]);
        shell.update_in(&mut opened.window, |shell, _, _| {
            let backend = shell.settings_backend().expect("settings");
            let key = Key::new(KEYBINDING_OVERRIDES);
            backend.set(&key, Value::Map(unbound)).expect("stored");
        });
        opened.window.run_until_parked();
        assert!(!hint(&mut opened), "an unbound command draws none");
    }

    fn search_is_live(opened: &mut Opened) -> bool {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let live = shell.live_contextual(window, cx);
            live.contains(&ContextualCommand::Search)
        })
    }

    fn lift_the_halted_startup(
        shell: &mut ShellView,
        cx: &mut Context<'_, ShellView>,
    ) {
        let gate = &shell.startup;
        gate.update(cx, |gate, cx| gate.apply(startup::Input::Restarted, cx));
    }

    #[gpui::test]
    fn search_is_live_until_a_modal_covers_the_shell(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, _, cx| {
            lift_the_halted_startup(shell, cx);
        });
        assert!(search_is_live(&mut opened), "no files tree has to show");
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.ask_rename((&terminal, "shell"), window, cx);
        });
        assert!(!search_is_live(&mut opened), "a prompt covers the shell");
    }

    fn forwarded(
        opened: &Opened,
        binding: &str,
    ) -> bool {
        let told = opened
            .mock
            .calls()
            .into_iter()
            .rev()
            .find_map(|call| match call {
                webview::Call::Eval { script, .. } if script.contains("keybindings") => {
                    Some(script)
                },
                _ => None,
            });
        told.is_some_and(|script| script.contains(binding))
    }

    fn escape_forwarded(opened: &Opened) -> bool {
        forwarded(opened, "sidebar.dismissDrawer")
    }

    fn activate(window: &mut gpui::VisualTestContext) {
        window.update(|window, _| window.activate_window());
        window.run_until_parked();
    }

    #[gpui::test]
    fn pages_hear_escape_while_the_window_with_the_keyboard_shows_a_drawer(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        register_chat(&mut opened);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        activate(&mut pip);
        pip.simulate_keystrokes(&keys_of(ShellCommand::ToggleSidebar));
        pip.run_until_parked();
        assert!(escape_forwarded(&opened), "the floating drawer opened");
        activate(&mut opened.window);
        assert!(!escape_forwarded(&opened), "the main window has none");
        activate(&mut pip);
        assert!(escape_forwarded(&opened), "back in the floating window");
        let rebound = BTreeMap::from([("tabs.new".to_owned(), "mod+k".to_owned())]);
        opened.shell.update(&mut opened.window, |shell, _| {
            let backend = shell.settings_backend().expect("settings");
            let key = Key::new(KEYBINDING_OVERRIDES);
            backend.set(&key, Value::Map(rebound)).expect("stored");
        });
        opened.window.run_until_parked();
        assert!(forwarded(&opened, "mod+k"), "the new chord reached pages");
        assert!(escape_forwarded(&opened), "judged by the floating window");
        pip.simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(700.0)));
        pip.run_until_parked();
        assert!(!escape_forwarded(&opened), "wide enough to dock the panel");
    }

    fn panes_and_search_after(
        opened: &mut Opened,
        keys: &str,
    ) -> (usize, bool) {
        opened.window.simulate_keystrokes(keys);
        opened.window.run_until_parked();
        let panes = opened.shell.read_with(&opened.window, |shell, _| {
            let tabs = shell.state.layout().tabs().iter();
            tabs.map(|tab| tab.pane_ids().len()).sum()
        });
        (panes, opened.window.debug_bounds("space-search").is_some())
    }

    #[gpui::test]
    fn a_chord_holding_a_modifier_it_does_not_name_is_left_to_the_system(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let other = if cfg!(target_os = "macos") {
            "ctrl"
        } else {
            "super"
        };
        let terminal = keys_of(ShellCommand::NewTerminal);
        let (before, _) = panes_and_search_after(&mut opened, &format!("{other}-secondary-f"));
        let held = panes_and_search_after(&mut opened, &format!("{other}-{terminal}"));
        assert_eq!(held, (before, false), "neither chord was taken");
        let (_, searching) = panes_and_search_after(&mut opened, "secondary-f");
        assert!(searching, "the chord itself still searches");
    }

    #[test]
    fn an_override_left_over_for_a_retired_command_changes_nothing() {
        let stored = Value::Map(BTreeMap::from([(
            "agent.toggleViewMode".to_owned(),
            "mod+/".to_owned(),
        )]));
        assert_eq!(keymap_for((Some(&stored), None), &[]), Keymap::defaults());
    }

    #[test]
    fn nothing_stored_or_a_wrong_shape_means_the_defaults() {
        for stored in [None, Some(Value::Text("x".to_owned()))] {
            assert_eq!(keymap_for((stored.as_ref(), None), &[]), Keymap::defaults());
        }
    }
}
