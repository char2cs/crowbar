use async_channel::Sender;
use gpui::{Context, point, px};
use layout::{GestureInput, GestureStep, Reach, ScrollFacts, SwipePart};
use layoutview::SwipeTarget;
use platform::{ScrollPhase, ScrollSample};

use crate::panes::surface::content::setting::single_precision::single_precision;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::hosts::swipe::input::swipe_aim::SwipeAim;
use crate::shell::shell_view::drive::hosts::swipe::input::swipe_input::SwipeInput;

impl ShellView {
    pub(super) fn on_scroll_sample(
        &mut self,
        sample: ScrollSample,
        gesture: u64,
        cx: &mut Context<'_, Self>,
    ) {
        if matches!(sample.phase, ScrollPhase::MayBegin | ScrollPhase::Began) {
            self.touch_swipe(&sample, gesture, cx);
        }
        if self.pane_area.swipes.aimed != Some(gesture) {
            return;
        }
        if sample.ctrl || sample.phase == ScrollPhase::Cancelled {
            return self.cancel_swipe(cx);
        }
        match sample.phase {
            ScrollPhase::Began | ScrollPhase::Changed => self.move_swipe(&sample, cx),
            ScrollPhase::Ended => {
                self.move_swipe(&sample, cx);
                self.feed_swipe(GestureInput::Lift { at: sample.at }, cx);
            },
            ScrollPhase::MayBegin | ScrollPhase::Cancelled | ScrollPhase::Momentum => {},
        }
    }

    fn touch_swipe(
        &mut self,
        sample: &ScrollSample,
        gesture: u64,
        cx: &mut Context<'_, Self>,
    ) {
        if self.pane_area.swipes.aimed != Some(gesture) {
            self.cancel_swipe(cx);
        }
        let target = self.swipe_target_at(sample, cx);
        self.pane_area.swipes.aimed = target.is_some().then_some(gesture);
        let Some(target) = target else {
            return;
        };
        let touch = GestureInput::Touch {
            part: target.part,
            point: target.local,
        };
        let GestureStep::Probe { serial, .. } = self.pane_area.swipes.gesture.feed(touch) else {
            return;
        };
        let group = target.group.clone();
        self.pane_area
            .swipes
            .aim(serial, SwipeAim { group, gesture });
        if let Some(facts) = self.facts_at(serial, &target, cx) {
            self.answer_swipe(serial, facts, cx);
        }
    }

    fn swipe_target_at(
        &self,
        sample: &ScrollSample,
        cx: &mut Context<'_, Self>,
    ) -> Option<SwipeTarget> {
        let seat = self.seat_scrolled(sample)?;
        let (x, y) = sample.position;
        let at = point(px(single_precision(x)), px(single_precision(y)));
        let cover = self.cover_of(seat).read(cx);
        let under_card = cover.cards().iter().any(|card| card.contains(&at));
        let taken = sample.ctrl || under_card || self.swipe_blocked(seat, cx);
        if taken {
            return None;
        }
        self.layout_of(seat).read(cx).swipe_target(at)
    }

    fn facts_at(
        &self,
        serial: u64,
        target: &SwipeTarget,
        cx: &mut Context<'_, Self>,
    ) -> Option<ScrollFacts> {
        if target.part == SwipePart::TabBar {
            let layout = self.layout_holding(&target.group);
            let tabs = layout.read(cx).strip_reach(&target.group);
            return Some(of_tab_bar(tabs));
        }
        let Some(pane) = &target.pane else {
            return Some(ScrollFacts::STILL);
        };
        let native = self.source.native();
        if native.is_native(pane) {
            return Some(native.scroll_facts(pane, cx));
        }
        let reply = reply_into(self.pane_area.swipes.wire.inputs(), serial);
        let asked = self.state.host().probe(pane, target.local, reply);
        let error = asked.err()?;
        tracing::debug!(%error, "the page cannot be asked, so it keeps the swipe");
        Some(ScrollFacts::KEEPS)
    }

    fn move_swipe(
        &mut self,
        sample: &ScrollSample,
        cx: &mut Context<'_, Self>,
    ) {
        let scroll = (single_precision(sample.dx), single_precision(sample.dy));
        if scroll == (0.0, 0.0) {
            return;
        }
        let (finger, at) = (finger_of(sample, scroll), sample.at);
        self.feed_swipe(GestureInput::Move { finger, scroll, at }, cx);
    }

    fn feed_swipe(
        &mut self,
        input: GestureInput,
        cx: &mut Context<'_, Self>,
    ) {
        let step = self.pane_area.swipes.gesture.feed(input);
        self.take_swipe_step(step, self.pane_area.swipes.latest, cx);
    }

    pub(super) fn answer_swipe(
        &mut self,
        serial: u64,
        facts: ScrollFacts,
        cx: &mut Context<'_, Self>,
    ) {
        let probed = GestureInput::Probed { serial, facts };
        let step = self.pane_area.swipes.gesture.feed(probed);
        self.take_swipe_step(step, serial, cx);
    }

    fn take_swipe_step(
        &mut self,
        step: GestureStep,
        serial: u64,
        cx: &mut Context<'_, Self>,
    ) {
        match step {
            GestureStep::Claim(claim) => self.claim_swipe(claim, serial, cx),
            GestureStep::Advance { delta, at } => self.advance_swipe(delta, at, cx),
            GestureStep::Release { at } => self.release_swipe(at, cx),
            GestureStep::Abort => self.abort_swipe(cx),
            GestureStep::Idle | GestureStep::Probe { .. } => {},
        }
    }
}

fn of_tab_bar(tabs: Reach) -> ScrollFacts {
    ScrollFacts {
        handle: true,
        x: tabs,
        ..ScrollFacts::STILL
    }
}

fn finger_of(
    sample: &ScrollSample,
    (x, y): (f32, f32),
) -> (f32, f32) {
    if sample.inverted {
        return (x, y);
    }
    (-x, -y)
}

fn reply_into(
    replies: Sender<SwipeInput>,
    serial: u64,
) -> impl Fn(ScrollFacts) + Send + 'static {
    move |facts| {
        let sent = replies.try_send(SwipeInput::Probed { serial, facts });
        sent.unwrap_or_else(|error| tracing::debug!(%error, "a page answered a closed window"));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use layout::{Edge, IdeStop};
    use platform::{ScrollPhase, ScrollVerdict};

    use crate::panes::surface::kinds::core::core_panes::{BROWSER, TERMINAL};
    use crate::shell::shell_view::drive::hosts::swipe::test_support::{
        MESSAGES, Trackpad, first_chat, sample,
    };
    use crate::shell::shell_view::pips::test_support::{float_at, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{panes_of, run};

    #[gpui::test]
    fn messages_keep_every_vertical_swipe(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let before = pad.rest();
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(MESSAGES);
        assert_eq!(pad.drag(Edge::Top), ScrollVerdict::Pass);
        pad.lift();
        assert_eq!((pad.rest(), pad.held()), (before, None));
    }

    #[gpui::test]
    fn a_sideways_swipe_over_the_messages_brings_the_ide_from_the_side(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.answer(MESSAGES);
        pad.drag(Edge::Left);
        pad.lift();
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right));
    }

    #[gpui::test]
    fn a_browser_page_keeps_its_swipes_and_the_tab_bar_moves_the_shell(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        run(&mut pad.opened, ShellCommand::NewBrowser);
        let open = pad.rest();
        assert!(matches!(open, IdeStop::Dock(Edge::Right)), "{open:?}");
        let browser = pad
            .opened
            .shell
            .read_with(&pad.opened.window, |shell, _| panes_of(shell, BROWSER));
        let page = pad.content(&browser[0]);
        let asked = pad.asked().len();
        pad.touch(page);
        assert_eq!(pad.drag(Edge::Right), ScrollVerdict::Pass);
        pad.lift();
        assert_eq!((pad.rest(), pad.held()), (open, None));
        assert_eq!(pad.asked().len(), asked, "a site is never asked");
        let bar = pad.tab_bar();
        pad.touch(bar);
        assert_eq!(pad.drag(Edge::Right), ScrollVerdict::Swallow);
        pad.lift();
        assert_eq!(pad.rest(), IdeStop::Closed(Edge::Right), "toward its edge");
    }

    #[gpui::test]
    fn a_terminal_with_nothing_to_scroll_yields_the_swipe(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        run(&mut pad.opened, ShellCommand::NewTerminal);
        let terminal = pad
            .opened
            .shell
            .read_with(&pad.opened.window, |shell, _| panes_of(shell, TERMINAL));
        let screen = pad.content(&terminal[0]);
        pad.touch(screen);
        pad.drag(Edge::Right);
        pad.lift();
        assert_eq!(pad.rest(), IdeStop::Closed(Edge::Right));
    }

    #[gpui::test]
    fn a_page_that_never_answers_does_not_wedge_the_next_swipe(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        pad.touch(header);
        pad.drag(Edge::Top);
        pad.touch(header);
        pad.drag(Edge::Top);
        pad.lift();
        pad.swipe_open_from_header(Edge::Left);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right));
    }

    #[gpui::test]
    fn no_swipe_while_a_modal_covers_the_window(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        let (shell, chat) = (pad.opened.shell.clone(), pad.chat.clone());
        shell.update_in(&mut pad.opened.window, |shell, window, cx| {
            shell.ask_rename((&chat, "Chat"), window, cx);
        });
        pad.opened.window.run_until_parked();
        pad.touch(header);
        assert!(pad.asked().is_empty(), "not even asked");
        assert_eq!(pad.drag(Edge::Top), ScrollVerdict::Pass);
        assert_eq!(pad.held(), None);
    }

    #[gpui::test]
    fn another_window_s_scrolls_never_move_the_shell(cx: &mut TestAppContext) {
        let mut pad = Trackpad::over_a_shell(cx);
        let header = pad.chat_header();
        let far = platform::ScrollSample {
            window_view: Some(99),
            ..sample(ScrollPhase::Began, header, (0.0, 0.0))
        };
        assert_eq!(pad.send(far), ScrollVerdict::Pass);
        assert_eq!(pad.asked(), Vec::new());
    }

    fn rest_of(
        pad: &Trackpad,
        chat: &protocol::PaneId,
    ) -> Option<IdeStop> {
        pad.opened.shell.read_with(&pad.opened.window, |shell, cx| {
            let rest = shell.layout_holding(chat).read(cx).ide_rest(chat);
            rest.map(|rest| rest.from)
        })
    }

    #[gpui::test]
    fn a_swipe_in_a_floating_window_brings_out_that_window_s_ide(cx: &mut TestAppContext) {
        let opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let docked_chat = first_chat(&opened, docked);
        let mut pad = Trackpad::over_a_floating_window(opened, (floated, 10));
        let home = rest_of(&pad, &docked_chat);
        pad.swipe_open_from_header(Edge::Left);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right), "the floating one");
        assert_eq!(rest_of(&pad, &docked_chat), home, "the docked one stays");
    }

    #[gpui::test]
    fn each_floating_window_s_swipes_move_only_its_own_ide(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let [first, second] = [tabs(&opened)[0], tabs(&opened)[1]];
        let first_chat = first_chat(&opened, first);
        let _first = float_at(&mut opened, (first, webview::ParentWindow::X11(11)));
        let mut pad = Trackpad::over_a_floating_window(opened, (second, 10));
        let before = rest_of(&pad, &first_chat);
        pad.swipe_open_from_header(Edge::Left);
        assert_eq!(pad.rest(), IdeStop::Dock(Edge::Right), "the swiped one");
        assert_eq!(rest_of(&pad, &first_chat), before, "the other one");
    }
}
