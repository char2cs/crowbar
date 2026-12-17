mod leaving;

use std::slice;

use gpui::{Context, Entity, Subscription, Window};
use keymap::ShellCommand;
use layout::Command;
use layoutview::{LayoutEvent, LayoutView};
use protocol::PaneId;
use sidebarview::Sidebar;
use ui::ToastKind;

use crate::panes::kinds::core_panes;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::assembly::built::Built;
use crate::shell::shell_view::assembly::stage::measured::Measured;
use crate::shell::shell_view::pips::WindowSpot;
use crate::shell::window::notice_key::NoticeKey;
use crate::shell::window::pixels;

type Handing = fn(&mut ShellState, Vec<Command>);

const WINDOW_CANNOT_HOST: &str = "This window cannot show panes: it is not an X11 window. Restart Crowbar under X11 or XWayland.";

impl ShellView {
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
            cx.on_app_quit(|this, _| this.close_before_quitting()),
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

    fn close_before_quitting(&mut self) -> impl Future<Output = ()> + use<> {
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
}

fn save_failure<E: std::fmt::Display>(saved: &Result<(), E>) -> Option<String> {
    saved
        .as_ref()
        .err()
        .map(|error| format!("Sidebar preferences could not be saved: {error}"))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_failed_save_says_why_and_a_good_one_says_nothing() {
        let cases = [
            (Ok(()), None),
            (
                Err("disk full"),
                Some("Sidebar preferences could not be saved: disk full".to_owned()),
            ),
        ];
        for (saved, expected) in cases {
            assert_eq!(save_failure(&saved), expected);
        }
    }
}
