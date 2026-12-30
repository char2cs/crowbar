use std::time::Duration;

use gpui::{AnyElement, App, Context, IntoElement, Styled, WeakEntity, Window, canvas};

use crate::look::turns::Turns;
use crate::view::View;
use crate::view::draw::rowset::tell;

impl View {
    pub(crate) fn turning(
        turns: Turns,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let view = cx.weak_entity();
        let probe = canvas(
            |_, _, _| {},
            move |_, (), window, cx| wake(turns.wakes_in(), (&view, window), cx),
        );
        probe.absolute().size_0().into_any_element()
    }

    fn wait_for_turn(
        &mut self,
        wait: Duration,
        cx: &Context<'_, Self>,
    ) {
        if self.turn.is_some() {
            return;
        }
        self.turn = Some(cx.spawn(async move |this, cx| {
            cx.background_executor().timer(wait).await;
            this.update(cx, Self::turned)
                .unwrap_or_else(|error| tracing::debug!(%error, "closed before a turn"));
        }));
    }

    fn turned(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.turn = None;
        cx.notify();
    }
}

fn wake(
    wait: Option<Duration>,
    (view, window): (&WeakEntity<View>, &Window),
    cx: &mut App,
) {
    match wait {
        None => {},
        Some(Duration::ZERO) => window.request_animation_frame(),
        Some(wait) => tell(view, cx, |view, cx| view.wait_for_turn(wait, cx)),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, UpdateGlobal as _};
    use sidebar::Row;
    use ui::{Motion, Rotation};

    use super::*;
    use crate::test_support::rows::{subtitle, thread};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    const HALF_A_SLIDE: Duration = Duration::from_millis(90);

    fn told(texts: &[&str]) -> Row {
        let mut row = thread("a", 0, "Sync");
        row.subtitle = subtitle(texts);
        row
    }

    fn showing<'a>(
        cx: &'a mut TestAppContext,
        texts: &[&str],
    ) -> Screen<'a> {
        let space = (project("here", "home"), vec![told(texts)]);
        Screen::open(cx, Shell::new(vec![space]))
    }

    fn lines(screen: &mut Screen<'_>) -> [bool; 2] {
        ["line 0", "line 1"].map(|line| screen.cx.debug_bounds(line).is_some())
    }

    fn pass(
        screen: &mut Screen<'_>,
        time: Duration,
    ) {
        screen.cx.executor().advance_clock(time);
        screen.cx.run_until_parked();
    }

    #[gpui::test]
    fn two_texts_take_turns_and_slide(cx: &mut TestAppContext) {
        let mut screen = showing(cx, &["main", "2 changes"]);
        let value = screen.element("row home a").value;
        assert_eq!(value.as_deref(), Some("main, 2 changes"));
        assert_eq!(lines(&mut screen), [true, false]);
        pass(&mut screen, Rotation::SWAP_EVERY);
        screen.wait(HALF_A_SLIDE);
        assert_eq!(lines(&mut screen), [true, true], "one slides out");
        screen.wait(HALF_A_SLIDE);
        assert_eq!(lines(&mut screen), [false, true]);
        pass(&mut screen, Rotation::SWAP_EVERY);
        assert_eq!(lines(&mut screen), [true, true], "it woke by itself");
    }

    #[gpui::test]
    fn with_reduced_motion_the_text_changes_without_a_slide(cx: &mut TestAppContext) {
        let mut screen = showing(cx, &["main", "2 changes"]);
        screen
            .cx
            .update(|_, cx| Motion::set_global(cx, Motion::reduced()));
        screen.draw();
        pass(&mut screen, Rotation::SWAP_EVERY);
        assert_eq!(lines(&mut screen), [false, true]);
    }

    #[gpui::test]
    fn a_row_with_one_text_never_wakes_the_lists(cx: &mut TestAppContext) {
        for (texts, waits) in [(&["main"][..], false), (&["main", "2 changes"], true)] {
            let screen = showing(cx, texts);
            let is_waiting = |view: &View, _: &App| view.turn.is_some();
            assert_eq!(screen.view.read_with(screen.cx, is_waiting), waits);
        }
    }
}
