use gpui::Context;
use layout::{Claim, Command, IdeStop, IdeSwipe};
use protocol::PaneId;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::hosts::swipe::input::live_swipe::LiveSwipe;

impl ShellView {
    pub(crate) fn swipe_blocked(
        &self,
        seat: Seat,
        cx: &Context<'_, Self>,
    ) -> bool {
        self.modal_open(cx) || self.cover_of(seat).read(cx).whole()
    }

    pub(crate) fn claim_swipe(
        &mut self,
        claim: Claim,
        serial: u64,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(aim) = self.pane_area.swipes.aims.get(&serial).cloned() else {
            return;
        };
        if self.swipe_blocked(self.seat_of_pane(&aim.group), cx) {
            return;
        }
        let lifted = claim.lifted;
        let Some((from, swipe)) = self.begin_swipe(claim, &aim.group, cx) else {
            return;
        };
        self.pane_area.swipes.wire.claim(aim.gesture);
        let group = aim.group;
        self.pane_area.swipes.live = Some(LiveSwipe { group, swipe });
        self.hold_swipe(cx);
        if matches!(from, IdeStop::Closed(_)) {
            self.open_under_swipe(cx);
        }
        if let Some(at) = lifted {
            self.release_swipe(at, cx);
        }
    }

    fn begin_swipe(
        &self,
        claim: Claim,
        group: &PaneId,
        cx: &Context<'_, Self>,
    ) -> Option<(IdeStop, IdeSwipe)> {
        let layout = self.layout_holding(group).read(cx);
        let rest = layout.ide_rest(group)?;
        let mut swipe = IdeSwipe::begin(claim, rest.from, rest.area, rest.share);
        if rest.filled {
            swipe = swipe.reopening_filled();
        }
        if let Some(drawn) = layout.catch_ide(group) {
            swipe = swipe.catching(drawn);
        }
        Some((rest.from, swipe))
    }

    fn hold_swipe(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(live) = &self.pane_area.swipes.live else {
            return;
        };
        let (group, drawn) = (&live.group, live.swipe.drawn());
        self.layout_holding(group)
            .update(cx, |layout, cx| layout.hold_ide(group, drawn, cx));
    }

    fn open_under_swipe(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(live) = &self.pane_area.swipes.live else {
            return;
        };
        let peek = Command::PeekIde {
            pane: live.group.clone(),
            edge: live.swipe.abort().edge,
        };
        self.state.run(vec![peek]);
        self.refresh(cx);
    }

    pub(crate) fn advance_swipe(
        &mut self,
        delta: f32,
        at: f64,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(live) = &mut self.pane_area.swipes.live else {
            return;
        };
        live.swipe.advance(delta, at);
        self.hold_swipe(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use layout::{Edge, IdeStop};
    use platform::{ScrollPhase, ScrollVerdict};
    use webview::Call;

    use crate::shell::shell_view::drive::hosts::swipe::test_support::{
        HEADER, Trackpad, step_toward,
    };
    use crate::shell::shell_view::test_support::run;
    use crate::shell::window::frame::pixels;

    fn claim_upward_from_the_header(pad: &mut Trackpad) {
        let header = pad.chat_header();
        pad.touch(header);
        assert_eq!(pad.asked().len(), 1, "one question per gesture");
        let waiting = pad.drag(Edge::Top);
        assert_eq!(
            waiting,
            ScrollVerdict::Pass,
            "the page has it until it says"
        );
        assert_eq!(pad.held(), None);
        pad.answer(HEADER);
        assert!(pad.held().is_some(), "the card is under the fingers");
        let delta = step_toward(Edge::Top);
        let claimed = pad.phase(ScrollPhase::Changed, delta);
        assert_eq!(claimed, ScrollVerdict::Swallow);
        pad.lift();
        let coasting = pad.phase(ScrollPhase::Momentum, delta);
        assert_eq!(coasting, ScrollVerdict::Swallow);
    }

    #[gpui::test]
    fn a_swipe_up_from_the_header_docks_the_ide_at_the_bottom_and_remembers_it(
        cx: &mut TestAppContext
    ) {
        let mut pad = Trackpad::over_a_shell(cx);
        assert!(matches!(pad.rest(), IdeStop::Closed(_)));
        claim_upward_from_the_header(&mut pad);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Bottom));
        assert_eq!(pad.held(), None, "released and landed");
        run(&mut pad.opened, ShellCommand::ToggleEditor);
        assert!(matches!(pad.rest(), IdeStop::Closed(_)));
        run(&mut pad.opened, ShellCommand::ToggleEditor);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Bottom), "remembered");
    }

    #[gpui::test]
    fn the_card_moves_with_the_fingers_and_the_ide_opens_under_it(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(HEADER);
        let delta = step_toward(Edge::Top);
        pad.phase(ScrollPhase::Changed, delta);
        assert!(matches!(pad.rest(), IdeStop::Dock(_)), "open while held");
        let tops: Vec<f32> = (0..3)
            .map(|_| {
                pad.phase(ScrollPhase::Changed, delta);
                pad.held().expect("held").frame.card.y
            })
            .collect();
        let (first, second) = (tops[0] - tops[1], tops[1] - tops[2]);
        assert!(first > 0.0, "up with the fingers: {tops:?}");
        assert!((first - second).abs() < 1.0, "step for step: {tops:?}");
    }

    #[gpui::test]
    fn a_card_caught_mid_glide_follows_from_where_it_is_drawn(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        pad.opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::default()));
        pad.swipe_open_from_header(Edge::Left);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right));
        let gliding = pad.held().expect("on its way").frame.card;
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(HEADER);
        pad.phase(ScrollPhase::Changed, (20.0, 0.0));
        let caught = pad.held().expect("caught").frame.card;
        let jumped = caught.x - gliding.x;
        assert!(jumped.abs() < 1.0, "{caught:?} from {gliding:?}");
        let delta = step_toward(Edge::Right);
        pad.phase(ScrollPhase::Changed, delta);
        let followed = pad.held().expect("held").frame.card.x;
        assert!(followed > caught.x, "{followed}");
    }

    #[gpui::test]
    fn swipes_back_to_back_each_take(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        for _ in 0..3 {
            pad.swipe_open_from_header(Edge::Left);
            assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right));
            let bar = pad.tab_bar();
            pad.touch(bar);
            pad.drag(Edge::Right);
            pad.lift();
            assert_eq!(pad.rest(), IdeStop::Closed(Edge::Right));
        }
    }

    #[gpui::test]
    fn a_swipe_lifted_before_the_page_answers_still_lands(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.drag(Edge::Top);
        pad.lift();
        pad.answer(HEADER);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Bottom));
        assert_eq!(pad.held(), None);
        let delta = step_toward(Edge::Top);
        let coasting = pad.phase(ScrollPhase::Momentum, delta);
        assert_eq!(coasting, ScrollVerdict::Swallow);
    }

    #[gpui::test]
    fn a_late_answer_never_swallows_a_newer_gesture(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.drag(Edge::Top);
        pad.lift();
        let first = *pad.asked().last().expect("asked");
        pad.touch(header);
        pad.opened.mock.answer(first, HEADER).expect("it listens");
        pad.opened.window.run_until_parked();
        let delta = step_toward(Edge::Top);
        let newer = pad.phase(ScrollPhase::Changed, delta);
        assert_eq!(newer, ScrollVerdict::Pass);
    }

    #[gpui::test]
    fn a_modal_appearing_before_the_page_answers_refuses_the_claim(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.drag(Edge::Top);
        let (shell, chat) = (pad.opened.shell.clone(), pad.chat.clone());
        shell.update_in(&mut pad.opened.window, |shell, window, cx| {
            shell.ask_rename((&chat, "Chat"), window, cx);
        });
        pad.opened.window.run_until_parked();
        pad.answer(HEADER);
        let delta = step_toward(Edge::Top);
        let after = pad.phase(ScrollPhase::Changed, delta);
        assert_eq!((after, pad.held()), (ScrollVerdict::Pass, None));
        assert!(matches!(pad.rest(), IdeStop::Closed(_)));
    }

    fn place_where_drawn(pad: &mut Trackpad) {
        let stage = pad.opened.window.debug_bounds("workspace-stage");
        let area = pixels::to_bounds(stage.expect("a drawn stage"));
        pad.opened
            .shell
            .update(&mut pad.opened.window, |shell, cx| {
                shell.pane_area.placement = Some((webview::ParentWindow::X11(9), area));
                cx.notify();
            });
        pad.opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_frame_under_the_fingers_resizes_the_chat_view_to_what_shows_and_repaints_nothing(
        cx: &mut TestAppContext
    ) {
        let mut pad = Trackpad::over_a_shell(cx);
        place_where_drawn(&mut pad);
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(HEADER);
        let delta = step_toward(Edge::Left);
        pad.phase(ScrollPhase::Changed, delta);
        let before = pad.opened.mock.calls().len();
        for _ in 0..12 {
            pad.phase(ScrollPhase::Changed, delta);
        }
        let calls = pad.opened.mock.calls().split_off(before);
        let repainted =
            |call: &Call| matches!(call, Call::SetBackground { .. } | Call::Eval { .. });
        assert!(!calls.iter().any(repainted), "{calls:?}");
        let placed = |call: &Call| match call {
            Call::Place { id, placement } => Some((*id, *placement)),
            _ => None,
        };
        let placed: Vec<_> = calls.iter().filter_map(placed).collect();
        let views: BTreeSet<_> = placed.iter().map(|(id, _)| *id).collect();
        assert_eq!(views.len(), 1, "the chat alone: {placed:?}");
        for (_, at) in &placed {
            assert_eq!(at.page, at.clip, "nothing of the page is only clipped");
        }
        let widths: BTreeSet<_> = placed
            .iter()
            .map(|(_, at)| at.page.width.to_bits())
            .collect();
        assert_eq!(widths.len(), 12, "a size for every frame: {placed:?}");
    }
}
