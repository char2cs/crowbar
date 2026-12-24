use gpui::{AnyWindowHandle, App, Entity, FocusHandle, Window};
use layoutview::LayoutView;
use protocol::PaneId;
use sidebarview::Sidebar;

use crate::panes::strip::tracking::focus::focused_chat::chat_of_tab;
use crate::panes::strip::tracking::focus::open_chats::panes_showing;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::pips::pip::Pip;

impl ShellView {
    fn pip_of(
        &self,
        seat: Seat,
    ) -> Option<&Pip> {
        let Seat::Pinned(tab) = seat else {
            return None;
        };
        self.pane_area.pips.0.get(&tab)
    }

    pub(crate) fn seat_of_window(
        &self,
        window: &Window,
    ) -> Seat {
        let id = window.window_handle().window_id();
        let pips = self.pane_area.pips.0.iter();
        let mut floating = pips.filter(|(_, pip)| pip.id() == id);
        floating
            .next()
            .map_or(Seat::Main, |(tab, _)| Seat::Pinned(*tab))
    }

    pub(crate) fn seat_of_pane(
        &self,
        pane: &PaneId,
    ) -> Seat {
        if self.state.host().is_panel(pane) {
            return self.seat_drawing(pane);
        }
        let tab = self.state.layout().tab_of(pane).map(layout::Tab::id);
        let pinned = tab.map(Seat::Pinned);
        pinned
            .filter(|seat| self.pip_of(*seat).is_some())
            .unwrap_or(Seat::Main)
    }

    pub(crate) fn window_of_seat(
        &self,
        seat: Seat,
    ) -> AnyWindowHandle {
        self.pip_of(seat)
            .map_or(self.pane_area.window, |pip| pip.window)
    }

    pub(crate) fn layout_of(
        &self,
        seat: Seat,
    ) -> &Entity<LayoutView> {
        self.pip_of(seat).map_or(&self.layout, |pip| &pip.layout)
    }

    pub(crate) fn sidebar_of(
        &self,
        seat: Seat,
    ) -> &Entity<Sidebar> {
        self.pip_of(seat).map_or(&self.sidebar, |pip| &pip.sidebar)
    }

    pub(crate) fn root_focus(
        &self,
        window: &Window,
    ) -> &FocusHandle {
        let seat = self.seat_of_window(window);
        self.pip_of(seat).map_or(&self.focus, |pip| &pip.focus)
    }

    pub(crate) fn focus_shell(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) {
        window.focus(self.root_focus(window), cx);
    }

    pub(crate) fn parent_of(
        &self,
        seat: Seat,
    ) -> Option<webview::ParentWindow> {
        let main = self.pane_area.placement.map(|(parent, _)| parent);
        self.pip_of(seat).and_then(Pip::parent).or(main)
    }

    pub(crate) fn cover_of(
        &self,
        seat: Seat,
    ) -> &Entity<ui::Cover> {
        self.pip_of(seat)
            .map_or(&self.pane_area.cover, |pip| &pip.cover)
    }

    pub(crate) fn follower_of(
        &self,
        seat: Seat,
    ) -> store::Follower {
        self.pip_of(seat)
            .map_or(store::Follower::MAIN, |pip| pip.follower)
    }

    pub(crate) fn space_of_seat(
        &self,
        seat: Seat,
    ) -> String {
        let shown = self.state.showing_in(seat);
        let space = shown
            .map(layout::Tab::space)
            .filter(|space| !space.is_empty());
        let named = space.map(str::to_owned);
        named
            .or_else(|| self.data.active_project())
            .unwrap_or_default()
    }

    pub(crate) fn place_of(
        &self,
        origin: &store::Origin,
    ) -> (Seat, Option<PaneId>) {
        let layout = self.state.layout();
        let thread = origin.thread.as_ref();
        let chat = thread.and_then(|thread| {
            panes_showing(layout, std::slice::from_ref(thread))
                .into_iter()
                .next()
        });
        let seat = chat.as_ref().map_or_else(
            || self.seat_of_follower(origin.window),
            |pane| self.seat_of_pane(pane),
        );
        let from = chat.or_else(|| self.state.showing_in(seat)?.focused().cloned());
        (seat, from)
    }

    fn seat_of_follower(
        &self,
        follower: store::Follower,
    ) -> Seat {
        let mut pips = self.pane_area.pips.0.iter();
        let asking = pips.find(|(_, pip)| pip.follower == follower);
        asking.map_or(Seat::Main, |(tab, _)| Seat::Pinned(*tab))
    }

    pub(crate) fn thread_space_of(
        &self,
        seat: Seat,
    ) -> String {
        let layout = self.state.layout();
        let tab = match seat {
            Seat::Main => return self.data.active_project().unwrap_or_default(),
            Seat::Pinned(tab) => layout.tab(tab),
        };
        let chat = tab.and_then(|tab| chat_of_tab(layout, tab));
        chat.and_then(|chat| self.data.chat_project(&chat))
            .unwrap_or_else(|| self.space_of_seat(seat))
    }

    pub(crate) fn layout_holding(
        &self,
        pane: &PaneId,
    ) -> &Entity<LayoutView> {
        self.layout_of(self.seat_of_pane(pane))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use layout::TabId;

    use crate::shell::shell_view::pips::test_support::{
        act_in, float, tab_of, tabs, with_two_tabs,
    };
    use crate::shell::shell_view::test_support::Opened;
    use crate::shell::shell_view::test_support::keys_of;

    #[gpui::test]
    fn a_shortcut_pressed_in_a_floating_window_acts_on_its_tab(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let mut pip = float(&mut opened, floated);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let before = [floated, docked].map(|tab| tab_of(&opened, tab));
        pip.simulate_keystrokes(&keys_of(ShellCommand::ToggleEditor));
        pip.run_until_parked();
        let after = [floated, docked].map(|tab| tab_of(&opened, tab));
        assert_ne!(after[0], before[0], "the floating tab changed");
        assert_eq!(after[1], before[1], "the docked tab did not");
    }

    fn panels(
        opened: &Opened,
        tab: TabId,
    ) -> (sidebar::Preferences, sidebar::Preferences) {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let pip = &shell.pane_area.pips.0[&tab];
            let floating = pip.sidebar.read(cx).preferences();
            (floating, shell.sidebar.read(cx).preferences())
        })
    }

    #[gpui::test]
    fn the_sidebar_shortcut_in_a_floating_window_toggles_that_window_s_sidebar(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let before = panels(&opened, tab);
        pip.simulate_keystrokes(&keys_of(ShellCommand::ToggleSidebar));
        pip.run_until_parked();
        let after = panels(&opened, tab);
        assert_ne!(after.0, before.0, "the floating window's sidebar toggled");
        assert_eq!(after.1, before.1, "the main window's did not");
    }

    #[gpui::test]
    fn a_page_pressed_in_a_floating_window_hands_the_keyboard_back_to_that_window(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let page = tab_of(&opened, tab).and_then(|tab| tab.pane_ids().first().cloned());
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage {
            pane: page.expect("the floating page"),
            text,
        };
        let kept = act_in(&opened.shell, &mut pip, |shell, window, cx| {
            shell.on_ipc(pressed, window, cx);
            shell.root_focus(window).is_focused(window) && !shell.focus.is_focused(window)
        });
        assert!(
            kept,
            "the floating window's own root took the keyboard back"
        );
        pip.run_until_parked();
        let before = panels(&opened, tab);
        pip.simulate_keystrokes(&keys_of(ShellCommand::ToggleSidebar));
        pip.run_until_parked();
        assert_ne!(
            panels(&opened, tab).0,
            before.0,
            "the floating sidebar toggled"
        );
    }
}
