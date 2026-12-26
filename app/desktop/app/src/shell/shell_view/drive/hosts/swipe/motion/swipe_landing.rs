use gpui::Context;
use layout::{Command, EditorView, GestureInput, IdeStop, Settled};
use protocol::PaneId;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::hosts::swipe::input::live_swipe::LiveSwipe;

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
        let ends = (swipe.release(at), swipe.abort());
        self.land_swipe(&group, (ends, ShellState::apply), cx);
    }

    pub(crate) fn abort_swipe(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(LiveSwipe { group, swipe }) = self.pane_area.swipes.live.take() else {
            return;
        };
        let back = ((swipe.abort(), swipe.abort()), ShellState::run as Placing);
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
        let seat = self.seat_of_pane(&live.group);
        let shown = self.state.showing_in(seat);
        let group = shown.and_then(|tab| tab.group_of(&live.group));
        let kept = group.is_some_and(|group| group.chat() == Some(&live.group));
        if !kept || self.swipe_blocked(seat, cx) {
            self.cancel_swipe(cx);
        }
    }

    fn land_swipe(
        &mut self,
        group: &PaneId,
        (ends, placing): ((Settled, Settled), Placing),
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.layout().tab_of(group).is_some() {
            self.settle_ide(group, (ends, placing), cx);
        }
        self.layout_holding(group).update(cx, |layout, cx| {
            layout.release_ide(group, ends.0, cx);
        });
    }

    fn settle_ide(
        &mut self,
        group: &PaneId,
        (ends, placing): ((Settled, Settled), Placing),
        cx: &mut Context<'_, Self>,
    ) {
        let (settled, from) = ends;
        let view = view_of(settled.form);
        let command = landing(group.clone(), (settled, from));
        let abandoned = matches!(command, Command::UnpeekIde { .. });
        let mut commands = vec![command];
        commands.extend(self.showing_elsewhere(group));
        let place = |this: &mut Self, cx: &mut Context<'_, Self>| {
            placing(&mut this.state, commands);
            this.refresh(cx);
        };
        if abandoned || view == EditorView::Closed {
            return place(self, cx);
        }
        self.following_focus(cx, place);
    }

    fn showing_elsewhere(
        &self,
        group: &PaneId,
    ) -> Option<Command> {
        let shown = self.state.showing_in(self.seat_of_pane(group))?;
        if shown.group_of(group).is_some() {
            return None;
        }
        let pane = shown.focused()?.clone();
        Some(Command::FocusPane { pane })
    }
}

fn landing(
    pane: PaneId,
    (settled, from): (Settled, Settled),
) -> Command {
    if settled.form == from.form {
        return Command::UnpeekIde { pane };
    }
    let (edge, view) = (settled.edge, view_of(settled.form));
    Command::PlaceIde { pane, edge, view }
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
    use keymap::ShellCommand;
    use layout::{Command, Edge, EditorView, IdeStop};
    use platform::{ScrollPhase, ScrollSample};

    use crate::shell::shell_view::drive::hosts::swipe::test_support::{
        HEADER, Trackpad, assert_put_back, hold, holding, sample, step_toward,
    };
    use crate::shell::shell_view::pips::test_support::{tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::run;
    use crate::shell::shell_view::test_support::{page_focuses, register_chat};

    fn show_as(
        pad: &mut Trackpad,
        view: EditorView,
    ) {
        let pane = pad.chat.clone();
        pad.opened
            .shell
            .update(&mut pad.opened.window, |shell, cx| {
                let edge = Edge::Bottom;
                let place = Command::PlaceIde { pane, edge, view };
                shell.apply_guarded(vec![place], cx);
            });
        pad.opened.window.run_until_parked();
    }

    fn hide(pad: &mut Trackpad) {
        run(&mut pad.opened, ShellCommand::ToggleEditor);
        assert!(matches!(pad.rest(), IdeStop::Closed(_)), "hidden");
    }

    fn abandon_a_leftward_swipe(pad: &mut Trackpad) {
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(HEADER);
        pad.drag(Edge::Left);
        assert!(pad.held().is_some(), "held");
        pad.phase(ScrollPhase::Cancelled, (0.0, 0.0));
        assert!(matches!(pad.rest(), IdeStop::Closed(_)), "put back");
    }

    #[gpui::test]
    fn an_abandoned_swipe_leaves_the_hidden_ide_to_come_back_as_it_was(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let cases = [
            (EditorView::Open, IdeStop::Dock(Edge::Bottom)),
            (EditorView::Cover, IdeStop::Full),
        ];
        for (view, was) in cases {
            show_as(&mut pad, view);
            hide(&mut pad);
            abandon_a_leftward_swipe(&mut pad);
            run(&mut pad.opened, ShellCommand::ToggleEditor);
            assert_eq!(pad.rest(), was, "{view:?}");
        }
    }

    #[gpui::test]
    fn a_closing_glide_caught_and_abandoned_keeps_how_the_ide_was(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        show_as(&mut pad, EditorView::Open);
        pad.opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::default()));
        hide(&mut pad);
        assert!(pad.held().is_some(), "still gliding away");
        abandon_a_leftward_swipe(&mut pad);
        run(&mut pad.opened, ShellCommand::ToggleEditor);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Bottom));
    }

    #[gpui::test]
    fn an_ide_hidden_while_filled_is_swiped_back_filled(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        show_as(&mut pad, EditorView::Cover);
        hide(&mut pad);
        pad.swipe_open_from_header(Edge::Left);
        assert_eq!(pad.rest(), IdeStop::Full);
    }

    #[gpui::test]
    fn deactivating_the_window_settles_a_held_swipe(cx: &mut TestAppContext) {
        let mut pad = holding(cx);
        pad.opened.window.deactivate_window();
        pad.opened.window.run_until_parked();
        assert_put_back(&mut pad);
    }

    fn holding_in_a_floating_window(cx: &mut TestAppContext) -> Trackpad {
        let opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        hold(Trackpad::over_a_floating_window(opened, (tab, 10)))
    }

    #[gpui::test]
    fn deactivating_a_floating_window_settles_its_held_swipe(cx: &mut TestAppContext) {
        let mut pad = holding_in_a_floating_window(cx);
        pad.window().deactivate_window();
        pad.window().run_until_parked();
        assert_put_back(&mut pad);
    }

    fn live(pad: &Trackpad) -> bool {
        let shell = &pad.opened.shell;
        shell.read_with(&pad.opened.window, |shell, _| {
            shell.pane_area.swipes.live.is_some()
        })
    }

    #[gpui::test]
    fn closing_a_floating_window_mid_swipe_settles_its_swipe(cx: &mut TestAppContext) {
        let mut pad = holding_in_a_floating_window(cx);
        let tab = tabs(&pad.opened)[0];
        assert!(pad.window().simulate_close(), "closed");
        pad.opened.window.run_until_parked();
        assert!(!live(&pad), "the swipe went with its window");
        pad.drag(Edge::Top);
        assert!(!live(&pad), "and the fingers no longer move it");
        pad.opened
            .shell
            .update(&mut pad.opened.window, |shell, cx| {
                shell.state.apply(vec![Command::ActivateTab { tab }]);
                shell.refresh(cx);
            });
        pad.opened.window.run_until_parked();
        assert_eq!(pad.held(), None, "nothing held at home");
        assert!(matches!(pad.rest(), IdeStop::Closed(_)), "{:?}", pad.rest());
    }

    #[gpui::test]
    fn a_modal_appearing_in_a_floating_window_mid_swipe_settles_it(cx: &mut TestAppContext) {
        let mut pad = holding_in_a_floating_window(cx);
        let (shell, chat) = (pad.opened.shell.clone(), pad.chat.clone());
        shell.update_in(pad.window(), |shell, window, cx| {
            shell.ask_rename((&chat, "Chat"), window, cx);
        });
        pad.window().run_until_parked();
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
                shell.state.keyboard.press();
                shell.state.keyboard.release();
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
            crate::system::test_support::open_chat(&mut shell.state, "t2");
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
