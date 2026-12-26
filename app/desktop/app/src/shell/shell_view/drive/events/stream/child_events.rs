use std::slice;

use gpui::{App, Context, Entity, Subscription, Window};
use keymap::ShellCommand;
use layout::Command;
use layoutview::{LayoutEvent, LayoutView};
use protocol::PaneId;
use sidebarview::Sidebar;
use ui::ToastKind;

use crate::panes::strip::tracking::dirty::close_guard::split_unsaved;
use crate::panes::surface::kinds::core::core_panes;
use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::dialogs::prompt::unsaved::queue::close_request::CloseRequest;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::built::Built;
use crate::shell::shell_view::compose::assembly::space::measured::Measured;
use crate::shell::shell_view::pips::WindowSpot;
use crate::shell::window::frame::pixels;
use crate::shell::window::notice::notice_key::NoticeKey;

type Handing = fn(&mut ShellState, Vec<Command>);

const WINDOW_CANNOT_HOST: &str = "This window cannot show panes: it is not an X11 window. Restart Crowbar under X11 or XWayland.";

impl ShellView {
    pub(super) fn tell_also_removed(
        &self,
        titles: &[String],
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.also_removed(titles, cx));
    }

    pub(crate) fn subscribe_children(
        built: &Built,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Subscription> {
        vec![
            cx.subscribe_in(&built.stage, window, |this, _, measured, window, cx| {
                this.on_stage_measured(*measured, window, cx);
            }),
            cx.subscribe_in(&built.tabs, window, |this, _, event, window, cx| {
                this.on_tabs(event, window, cx);
            }),
            cx.subscribe_in(&built.layout, window, |this, _, event, window, cx| {
                this.on_layout(event, window, cx);
            }),
            cx.subscribe(&built.pane_area.frozen, |this, _, painted, cx| {
                this.on_page_painted(painted, cx);
            }),
            cx.subscribe(
                &built.sidebar,
                |this, source, event: &sidebarview::Event, cx| {
                    this.on_sidebar(source, event, cx);
                },
            ),
            cx.observe_window_activation(window, Self::on_gpui_activation),
            cx.observe_global_in::<ui::WindowActivity>(window, Self::on_reported_activation),
            cx.observe_window_appearance(window, |this, window, cx| {
                this.follow_system_appearance(window.appearance(), cx);
            }),
            cx.on_app_quit(|this, cx| this.close_before_quitting(cx)),
            cx.on_focus_lost(window, |this, window, cx| window.focus(&this.focus, cx)),
            cx.observe_in(&built.sidebar, window, |this, _, window, cx| {
                this.follow_slide(cx);
                this.forward_bindings(window, cx);
            }),
            cx.observe_window_bounds(window, |this, window, cx| {
                this.pane_area.viewport = window.viewport_size();
                this.pane_area.spot = WindowSpot::of(window, cx);
                this.forward_bindings(window, cx);
            }),
        ]
    }

    fn close_before_quitting(
        &mut self,
        cx: &App,
    ) -> impl Future<Output = ()> + use<> {
        let editors = self.source.native().editors();
        editors.keep_drafts(&self.state.dirty().all(), cx);
        self.state.close_web_views();
        async {}
    }

    fn on_stage_measured(
        &mut self,
        Measured(bounds): Measured,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match webview::ParentWindow::from_window(window) {
            Ok(parent) => {
                self.watch_scrolls(parent);
                self.state.set_window_width(ui::app_window_width(window));
                self.pane_area.placement = Some((parent, pixels::to_bounds(bounds)));
                self.sync(cx);
            },
            Err(error) => {
                tracing::error!(%error, "the window cannot host web views");
                self.show_notice(
                    NoticeKey::Window,
                    (ToastKind::Error, WINDOW_CANNOT_HOST.into()),
                    cx,
                );
            },
        }
    }

    pub(crate) fn perform_tabs(
        &mut self,
        event: &viewtabs::Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            viewtabs::Event::Apply(commands) => self.apply_listed(commands, cx),
            viewtabs::Event::ToggleSidebar => {
                self.sidebar
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            },
            viewtabs::Event::DragOut { tab, position } => self.layout.update(cx, |layout, cx| {
                layout.tab_dragged_over(*tab, *position, cx);
            }),
            viewtabs::Event::DropOut { tab, position } => self.layout.update(cx, |layout, cx| {
                layout.tab_dropped(*tab, *position, cx);
            }),
            viewtabs::Event::DragCancel => self.layout.update(cx, LayoutView::tab_drag_cancelled),
            viewtabs::Event::Menu { tab, at } => self.open_tab_menu((*tab, *at), window, cx),
            viewtabs::Event::DropChat { chat, at } => self.drop_chat_on_strip(chat, *at, cx),
            _ => {},
        }
    }

    fn focus_tab(
        &mut self,
        (pane, hand): (&PaneId, Handing),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        hand(
            &mut self.state,
            vec![Command::FocusPane { pane: pane.clone() }],
        );
        self.source.native().focus(pane, window, cx);
    }

    pub(crate) fn perform_layout(
        &mut self,
        event: &LayoutEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            LayoutEvent::Apply(one) => return self.apply_from_strip(slice::from_ref(one), cx),
            LayoutEvent::StripFocus { pane } => {
                self.focus_tab((pane, ShellState::apply_from_strip), window, cx);
            },
            LayoutEvent::TabSelected { pane } => {
                self.focus_tab((pane, ShellState::apply), window, cx);
            },
            LayoutEvent::Announce(text) => {
                return self.show_notice(NoticeKey::Command, (ToastKind::Info, text.clone()), cx);
            },
            LayoutEvent::TabPath { action, path } => self.act_on_path((*action, path), window, cx),
            LayoutEvent::OpenChat {
                chat,
                tab,
                placement,
            } => self.drop_chat(chat, (*tab, placement), cx),
            LayoutEvent::OpenFile { path, chat, onto } => self.drop_file((path, chat, onto), cx),
            LayoutEvent::OpenHostFiles { paths, onto } => self.drop_host_files((paths, onto)),
            LayoutEvent::StageChat { chat } => {
                self.open_chat(core_panes::chat_params(chat), None, cx);
            },
            LayoutEvent::DropTab {
                tab,
                onto,
                placement,
            } => self.drop_view(*tab, (*onto, placement), cx),
            LayoutEvent::ReloadTab { pane } => return self.reload_tab(pane, cx),
            LayoutEvent::RenameTab { pane, current } => {
                return self.ask_rename((pane, current), window, cx);
            },
            LayoutEvent::Hovered => return self.sync(cx),
            LayoutEvent::NewThread => {
                return self.run_shell_command(ShellCommand::NewTab, window, cx);
            },
            _ => return,
        }
        self.refresh(cx);
    }

    fn on_sidebar(
        &mut self,
        _: Entity<Sidebar>,
        event: &sidebarview::Event,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            sidebarview::Event::Held(rows) => return self.close_held(rows, cx),
            sidebarview::Event::PressedOpen => return self.state.keyboard.undo_press(),
            sidebarview::Event::KeyboardTaken => {
                self.state.keyboard.lend();
                return self.sync(cx);
            },
            sidebarview::Event::KeyboardReturned => {
                self.state.keyboard.take_back();
                return self.sync(cx);
            },
            sidebarview::Event::PanelPlaced => return self.sync(cx),
            sidebarview::Event::PreferencesChanged => {},
            _ => return,
        }
        let preferences = self.sidebar.read(cx).preferences();
        let saved = self.ports.preferences.save(&preferences);
        match save_failure(&saved) {
            None => self.clear_notice(NoticeKey::Preferences, cx),
            Some(text) => {
                tracing::warn!(%text, "saving the sidebar preferences failed");
                self.show_notice(NoticeKey::Preferences, (ToastKind::Error, text), cx);
            },
        }
        self.apply_space_theme(cx);
        self.refresh(cx);
    }

    pub(crate) fn close_held(
        &mut self,
        rows: &[sidebar::RowId],
        cx: &mut Context<'_, Self>,
    ) {
        let chats: Vec<String> = rows.iter().map(|row| row.as_str().to_owned()).collect();
        self.close_leaving((&chats, &[]), Closing::Panes, cx);
    }

    pub(crate) fn close_departed(
        &mut self,
        left: (&[String], &[String]),
        cx: &mut Context<'_, Self>,
    ) {
        self.close_leaving(left, Closing::Departed, cx);
        self.state.forget_closed_in(left.1);
    }

    fn close_leaving(
        &mut self,
        (chats, spaces): (&[String], &[String]),
        closing: fn(Vec<Command>) -> Closing,
        cx: &mut Context<'_, Self>,
    ) {
        let on_screen = self.layout.read(cx).shown_tab();
        let on_screen = on_screen.and_then(|tab| Some((tab, self.owner_of(tab)?)));
        let scope = self.tab_scope();
        let commands = self.state.departing((chats, spaces), scope);
        let layout = self.state.layout();
        let (saved, unsaved) = split_unsaved(layout, commands, &self.state.dirty());
        if !saved.is_empty() {
            self.guard(closing(saved).into(), cx);
        }
        if let Some(shown) = on_screen {
            self.keep_showing(shown, cx);
        }
        if unsaved.is_empty() {
            return;
        }
        let request = CloseRequest {
            closing: closing(unsaved),
            gone: spaces.to_vec(),
        };
        self.guard(request, cx);
    }
}

pub(super) fn save_failure<E: std::fmt::Display>(saved: &Result<(), E>) -> Option<String> {
    saved
        .as_ref()
        .err()
        .map(|error| format!("Sidebar preferences could not be saved: {error}"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::strip::tracking::focus::open_chats;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
    use crate::shell::shell_view::test_support::{Opened, open_shell};
    use gpui::TestAppContext;

    #[derive(Clone, Copy, Debug)]
    enum Leaving {
        HeldForDeletion,
        Departed,
    }

    const LEAVING_CASES: [(Leaving, CloseChoice, bool); 4] = [
        (Leaving::HeldForDeletion, CloseChoice::Cancel, true),
        (Leaving::HeldForDeletion, CloseChoice::Discard, false),
        (Leaving::Departed, CloseChoice::Cancel, true),
        (Leaving::Departed, CloseChoice::Discard, false),
    ];

    #[gpui::test]
    fn a_departed_space_leaves_no_tab_to_reopen(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let reopenable = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.open_settings();
            let space = shell.state.space();
            shell.close_departed((&["t1".to_owned()], &[space]), cx);
            opened.space.delete("t1");
            shell.state.reopenable()
        });
        assert!(!reopenable);
    }

    fn with_an_unsaved_file_and_a_second_chat(opened: &mut Opened) -> [PaneId; 3] {
        let chat = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            let spec = PaneSpec::editor("t1", "src/a.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
            let second = open_chats::panes_showing(shell.state.layout(), &["t2".to_owned()]);
            shell.refresh(cx);
            [chat, file, second[0].clone()]
        })
    }

    fn still_open(
        opened: &Opened,
        panes: &[PaneId; 3],
    ) -> [bool; 3] {
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().clone());
        panes.each_ref().map(|pane| layout.pane(pane).is_some())
    }

    fn leave(
        shell: &mut ShellView,
        leaving: Leaving,
        cx: &mut Context<'_, ShellView>,
    ) {
        match leaving {
            Leaving::HeldForDeletion => shell.close_held(&["t1".into(), "t2".into()], cx),
            Leaving::Departed => {
                shell.close_departed((&["t1".to_owned(), "t2".to_owned()], &[]), cx);
            },
        }
    }

    fn answer(
        opened: &mut Opened,
        choice: CloseChoice,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.choose_closing(choice, window, cx);
        });
    }

    #[gpui::test]
    fn chats_leaving_close_their_saved_panes_at_once_and_ask_only_about_unsaved_ones(
        cx: &mut TestAppContext
    ) {
        for (leaving, choice, kept) in LEAVING_CASES {
            let mut opened = open_shell(cx);
            let panes = with_an_unsaved_file_and_a_second_chat(&mut opened);
            let shell = opened.shell.clone();
            shell.update(&mut opened.window, |shell, cx| leave(shell, leaving, cx));
            let asking = still_open(&opened, &panes);
            assert_eq!(asking, [true, true, false], "{leaving:?} {choice:?}");
            answer(&mut opened, choice);
            let answered = still_open(&opened, &panes);
            assert_eq!(answered, [kept, kept, false], "{leaving:?} {choice:?}");
        }
    }
}
