use protocol::PaneId;

use crate::panes::strip::tracking::focus::focused_chat::chat_of_tab;
use crate::panes::strip::tracking::focus::open_chats::panes_showing;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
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

    pub(crate) fn place_of(
        &self,
        origin: &store::Origin,
    ) -> (Seat, Option<PaneId>) {
        let layout = self.state.layout();
        let thread = origin.thread.as_ref().map(std::slice::from_ref);
        let chat = thread.and_then(|thread| panes_showing(layout, thread).into_iter().next());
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
        let mut tabs = self.state.layout().floating();
        let asking = tabs.find(|tab| self.follower_of(Seat::Pinned(*tab)) == follower);
        asking.map_or(Seat::Main, Seat::Pinned)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::pips::test_support::popped;

    const NOTHING: &str = r#"{"extensions":[]}"#;

    fn placed(
        shell: &ShellView,
        (window, thread): (store::Follower, Option<&str>),
    ) -> Seat {
        let thread = thread.map(str::to_owned);
        shell.place_of(&store::Origin { window, thread }).0
    }

    #[gpui::test]
    fn an_origin_is_placed_in_the_window_that_shows_its_thread_else_the_one_that_asked(
        cx: &mut TestAppContext
    ) {
        let popped = popped(cx, NOTHING);
        let floating = Seat::Pinned(popped.floated);
        popped
            .opened
            .shell
            .read_with(&popped.opened.window, |shell, _| {
                let window = shell.follower_of(floating);
                let asked = [Some("t2"), Some("t1"), None];
                let found = asked.map(|thread| placed(shell, (window, thread)));
                assert_eq!(found, [floating, Seat::Main, floating]);
                let spaces = [floating, Seat::Main].map(|seat| shell.thread_space_of(seat));
                assert_eq!(spaces, [shell.space_of_seat(floating), "p1".to_owned()]);
            });
    }
}
