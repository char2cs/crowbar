use gpui::Context;
use layout::{Command, EditorView, GestureInput, IdeStop, Settled};
use protocol::PaneId;

use super::live_swipe::LiveSwipe;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::ShellView;

type Placing = fn(&mut ShellState, Vec<Command>);

impl ShellView {
    pub(crate) fn release_swipe(
        &mut self,
        at: f64,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(LiveSwipe { group, swipe }) = self.pane_area.swipes.live.take() else {
            return;
        };
        self.land_swipe(&group, (swipe.release(at), ShellState::apply), cx);
    }

    pub(crate) fn abort_swipe(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(LiveSwipe { group, swipe }) = self.pane_area.swipes.live.take() else {
            return;
        };
        let back = (swipe.abort(), ShellState::run as Placing);
        self.land_swipe(&group, back, cx);
    }

    pub(crate) fn cancel_swipe(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.pane_area.swipes.gesture.feed(GestureInput::Cancel);
        self.abort_swipe(cx);
    }

    pub(crate) fn check_swipe(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(live) = &self.pane_area.swipes.live else {
            return;
        };
        let shown = self.state.showing();
        let group = shown.and_then(|tab| tab.group_of(&live.group));
        let kept = group.is_some_and(|group| group.chat() == Some(&live.group));
        if !kept || self.swipe_blocked(cx) {
            self.cancel_swipe(cx);
        }
    }

    fn land_swipe(
        &mut self,
        group: &PaneId,
        (settled, placing): (Settled, Placing),
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.layout().tab_of(group).is_some() {
            self.settle_ide(group, (settled, placing), cx);
        }
        self.layout.update(cx, |layout, cx| {
            layout.release_ide(group, settled.velocity, cx);
        });
    }

    fn settle_ide(
        &mut self,
        group: &PaneId,
        (settled, placing): (Settled, Placing),
        cx: &mut Context<'_, Self>,
    ) {
        let (pane, edge, view) = (group.clone(), settled.edge, view_of(settled.form));
        let mut commands = vec![Command::PlaceIde { pane, edge, view }];
        commands.extend(self.showing_elsewhere(group));
        let place = |this: &mut Self, cx: &mut Context<'_, Self>| {
            placing(&mut this.state, commands);
            this.refresh(cx);
        };
        if view == EditorView::Closed {
            return place(self, cx);
        }
        self.following_focus(cx, place);
    }

    fn showing_elsewhere(
        &self,
        group: &PaneId,
    ) -> Option<Command> {
        let shown = self.state.showing()?;
        if shown.group_of(group).is_some() {
            return None;
        }
        let pane = shown.focused()?.clone();
        Some(Command::FocusPane { pane })
    }
}

fn view_of(form: IdeStop) -> EditorView {
    match form {
        IdeStop::Closed(_) => EditorView::Closed,
        IdeStop::Dock(_) => EditorView::Open,
        IdeStop::Full => EditorView::Cover,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::{Edge, IdeStop};
    use platform::{ScrollPhase, ScrollSample};

    use crate::shell::shell_view::swipe::test_support::{
        HEADER, assert_put_back, holding, sample, step_toward,
    };
    use crate::shell::shell_view::tests::{page_focuses, register_chat};

    #[gpui::test]
    fn deactivating_the_window_settles_a_held_swipe(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        pad.opened.window.deactivate_window();
        pad.opened.window.run_until_parked();
        assert_put_back(&mut pad);
    }

    #[gpui::test]
    fn a_modal_appearing_mid_swipe_settles_it(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        let (shell, chat) = (pad.opened.shell.clone(), pad.chat.clone());
        shell.update_in(&mut pad.opened.window, |shell, window, cx| {
            shell.ask_rename((&chat, "Chat"), window, cx);
        });
        pad.opened.window.run_until_parked();
        assert_put_back(&mut pad);
    }

    #[gpui::test]
    fn a_settled_abort_leaves_the_keyboard_where_it_was(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        register_chat(&mut pad.opened);
        pad.opened
            .shell
            .update(&mut pad.opened.window, |shell, cx| {
                shell.state.keep_keyboard_in_shell();
                shell.sync(cx);
            });
        let before = page_focuses(&pad.opened.mock);
        pad.phase(ScrollPhase::Cancelled, (0.0, 0.0));
        let grabbed = page_focuses(&pad.opened.mock) - before;
        assert_eq!(grabbed, 0, "nothing the user did asked for it");
        assert_put_back(&mut pad);
    }

    #[gpui::test]
    fn the_system_cancelling_a_gesture_settles_it(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        pad.phase(ScrollPhase::Cancelled, (0.0, 0.0));
        assert_put_back(&mut pad);
    }

    #[gpui::test]
    fn a_new_gesture_settles_a_swipe_whose_end_never_came(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        let header = pad.chat_header();
        pad.touch(header);
        assert_eq!(pad.held(), None);
        assert!(matches!(pad.rest(), IdeStop::Closed(_)));
        pad.answer(HEADER);
        pad.drag(Edge::Left);
        pad.lift();
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right));
    }

    #[gpui::test]
    fn a_control_scroll_is_a_zoom_and_never_a_swipe(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        let delta = step_toward(Edge::Top);
        let zoom = ScrollSample {
            ctrl: true,
            ..sample(ScrollPhase::Changed, pad.pointer, delta)
        };
        pad.send(zoom);
        assert_put_back(&mut pad);
    }

    #[gpui::test]
    fn the_chat_going_away_mid_swipe_releases_the_hold(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        let (shell, chat) = (pad.opened.shell.clone(), pad.chat.clone());
        shell.update(&mut pad.opened.window, |shell, cx| {
            shell.close_departed((&["t1".to_owned()], &[]), cx);
        });
        pad.opened.window.run_until_parked();
        let gone = shell.read_with(&pad.opened.window, |shell, _| {
            shell.state.layout().pane(&chat).is_none()
        });
        assert!(gone, "the chat left");
        assert_eq!(pad.held(), None);
        let live = shell.read_with(&pad.opened.window, |shell, _| {
            shell.pane_area.swipes.live.is_some()
        });
        assert!(!live);
    }

    #[gpui::test]
    fn another_tab_taking_the_screen_mid_swipe_stays_on_screen(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        let shell = pad.opened.shell.clone();
        pad.opened.space.know(("t2", "p1"));
        let shown = shell.update(&mut pad.opened.window, |shell, cx| {
            crate::test_support::open_chat(&mut shell.state, "t2");
            let shown = shell.state.showing().map(layout::Tab::id);
            shell.refresh(cx);
            shown
        });
        pad.opened.window.run_until_parked();
        let (after, live, open) = shell.read_with(&pad.opened.window, |shell, _| {
            let layout = shell.state.layout();
            let tab = layout.tab_of(&pad.chat);
            let group = tab.and_then(|tab| tab.group_of(&pad.chat));
            (
                shell.state.showing().map(layout::Tab::id),
                shell.pane_area.swipes.live.is_some(),
                group.map(layout::PaneGroup::editor_open),
            )
        });
        assert_eq!(after, shown, "the new tab keeps the screen");
        assert!(!live);
        assert_eq!(open, Some(false), "the first tab is as it was");
    }
}
