use gpui::Context;
use layout::{Reach, ScrollFacts};
use terminal::{MouseTracking, ScreenBuffer};

use crate::terminal_view::TerminalView;

impl TerminalView {
    #[must_use]
    pub fn scroll_facts(&self) -> ScrollFacts {
        let reports = self.terminal.mouse_tracking() != MouseTracking::Off;
        if reports || self.terminal.screen_buffer() == ScreenBuffer::Alternate {
            return ScrollFacts::KEEPS;
        }
        let snapshot = self.terminal.snapshot();
        let (history, offset) = (snapshot.history_size, snapshot.display_offset);
        if history == 0 {
            return ScrollFacts::STILL;
        }
        let scrollback = Reach::Scrolls {
            back: offset < history,
            ahead: offset > 0,
        };
        ScrollFacts {
            y: scrollback,
            ..ScrollFacts::STILL
        }
    }

    pub(crate) fn scroll_to_top(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if matches!(self.scroll_facts().y, Reach::Scrolls { back: true, .. }) {
            let oldest = self.terminal.snapshot().history_size;
            self.terminal.set_display_offset(oldest);
            cx.notify();
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::{feed, open};

    const fn rows(y: Reach) -> ScrollFacts {
        let handle = false;
        let x = Reach::Fixed;
        ScrollFacts { handle, x, y }
    }

    const AT_LIVE_END: Reach = Reach::Scrolls {
        back: true,
        ahead: false,
    };
    const BETWEEN: Reach = Reach::Scrolls {
        back: true,
        ahead: true,
    };
    const AT_OLDEST: Reach = Reach::Scrolls {
        back: false,
        ahead: true,
    };

    #[gpui::test]
    fn the_scrollback_says_which_way_it_can_still_move(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let facts =
            |cx: &gpui::VisualTestContext| harness.view.read_with(cx, |v, _| v.scroll_facts());
        assert_eq!(facts(cx), rows(Reach::Fixed), "nothing to scroll");
        feed(&harness, cx, &"line\r\n".repeat(200));
        assert_eq!(facts(cx), rows(AT_LIVE_END), "at the live end");
        harness
            .view
            .update(cx, |view, _| view.terminal.set_display_offset(3));
        assert_eq!(facts(cx), rows(BETWEEN), "in the middle");
        harness
            .view
            .update(cx, |view, _| view.terminal.set_display_offset(100_000));
        assert_eq!(facts(cx), rows(AT_OLDEST), "at the oldest line");
        harness
            .view
            .update(cx, |view, _| view.terminal.set_display_offset(3));
        harness.view.update(cx, TerminalView::scroll_to_top);
        assert_eq!(facts(cx), rows(AT_OLDEST), "at the top once more");
    }

    #[gpui::test]
    fn a_program_that_owns_the_wheel_keeps_every_swipe(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let facts =
            |cx: &gpui::VisualTestContext| harness.view.read_with(cx, |v, _| v.scroll_facts());
        for (on, off) in [
            ("\x1b[?1049h", "\x1b[?1049l"),
            ("\x1b[?1000h", "\x1b[?1000l"),
        ] {
            feed(&harness, cx, on);
            assert_eq!(facts(cx), ScrollFacts::KEEPS, "{on:?}");
            feed(&harness, cx, off);
            assert_eq!(facts(cx), rows(Reach::Fixed), "{off:?}");
        }
    }
}
