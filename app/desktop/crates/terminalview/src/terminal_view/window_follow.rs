use gpui::{Context, Window};

use crate::terminal_view::TerminalView;
use crate::terminal_view::paint::FocusState;

impl TerminalView {
    pub(crate) fn follow_window(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.window.moved(window) {
            self.rebind(window, cx);
        }
    }

    fn rebind(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let entered = cx.on_focus_in(&self.focus, window, |view, _, cx| {
            view.focus_changed(FocusState::Focused, cx);
        });
        let left = cx.on_focus_out(&self.focus, window, |view, _, _, cx| {
            view.focus_changed(FocusState::Unfocused, cx);
        });
        self.window.hold(window, vec![entered, left]);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _,
        TestAppContext, VisualTestContext, Window, WindowHandle, div,
    };

    use crate::daemon::Link;
    use crate::paint_inputs::Settings;
    use crate::terminal_view::TerminalView;
    use crate::test_support::{Harness, draw, feed, sent, typed};

    struct Host(Option<Entity<TerminalView>>);

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().size_full().children(self.0.clone())
        }
    }

    fn hosted(cx: &mut TestAppContext) -> (Harness, WindowHandle<Host>, WindowHandle<Host>) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        let (link, peer) = Link::open();
        let mut view = None;
        let first = cx.add_window(|_, cx| {
            let terminal = cx.new(|cx| TerminalView::new(link, Settings::default(), cx));
            view = Some(terminal.clone());
            Host(Some(terminal))
        });
        let second = cx.add_window(|_, _| Host(None));
        let view = view.expect("a terminal");
        (Harness { view, peer }, first, second)
    }

    fn moved(
        harness: &Harness,
        (from, to): (WindowHandle<Host>, WindowHandle<Host>),
        cx: &mut TestAppContext,
    ) -> VisualTestContext {
        let view = harness.view.clone();
        let emptied = from.update(cx, |host, _, cx| {
            host.0 = None;
            cx.notify();
        });
        emptied.unwrap_or_else(|error| panic!("{error}"));
        let mut there = VisualTestContext::from_window(from.into(), cx);
        draw(&mut there);
        let filled = to.update(cx, |host, _, cx| {
            host.0 = Some(view);
            cx.notify();
        });
        filled.unwrap_or_else(|error| panic!("{error}"));
        let mut here = VisualTestContext::from_window(to.into(), cx);
        here.update(|window, _| window.activate_window());
        draw(&mut here);
        here
    }

    #[gpui::test]
    fn a_terminal_moved_to_another_window_reports_its_focus_there(cx: &mut TestAppContext) {
        let (harness, first, second) = hosted(cx);
        let mut there = VisualTestContext::from_window(first.into(), cx);
        draw(&mut there);
        feed(&harness, &mut there, "\x1b[?1004h");
        sent(&harness);
        let mut here = moved(&harness, (first, second), cx);
        here.update(|window, cx| harness.view.update(cx, |view, cx| view.focus(window, cx)));
        draw(&mut here);
        assert!(
            harness.view.read_with(&here, |view, _| view.focused),
            "focused there"
        );
        here.update(Window::blur);
        draw(&mut here);
        assert_eq!(
            typed(&harness),
            "\x1b[I\x1b[O",
            "reported from the new window"
        );
        let mut back = moved(&harness, (second, first), cx);
        back.update(|window, cx| harness.view.update(cx, |view, cx| view.focus(window, cx)));
        draw(&mut back);
        assert_eq!(typed(&harness), "\x1b[I", "and again once home");
    }
}
