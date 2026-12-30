use std::any::Any;
use std::rc::Rc;

use gpui::{Context, Window};
use platform::{ScrollSample, ScrollVerdict};
use webview::ParentWindow;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::events::stream::pump::drain;
use crate::shell::shell_view::drive::hosts::swipe::input::swipe_input::SwipeInput;

type Heard = Box<dyn Fn(ScrollSample) -> ScrollVerdict>;

impl ShellView {
    pub(crate) fn listen_for_swipes(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let inputs = self.pane_area.swipes.inputs.clone();
        cx.spawn_in(window, async move |this, cx| {
            drain(inputs, this, cx, Self::on_swipe_input).await;
        })
        .detach();
    }

    fn on_swipe_input(
        &mut self,
        input: SwipeInput,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match input {
            SwipeInput::Scroll { sample, gesture } => self.on_scroll_sample(sample, gesture, cx),
            SwipeInput::Probed { serial, facts } => self.answer_swipe(serial, facts, cx),
        }
    }

    pub(crate) fn watch_scrolls(
        &mut self,
        parent: ParentWindow,
    ) {
        if self.pane_area.swipes.monitor.is_some() {
            return;
        }
        if appkit_window_view(parent).is_none() {
            return;
        }
        let wire = Rc::clone(&self.pane_area.swipes.wire);
        self.pane_area.swipes.monitor = monitor(Box::new(move |sample| wire.hear(sample)));
    }

    pub(super) fn seat_scrolled(
        &self,
        sample: &ScrollSample,
    ) -> Option<Seat> {
        let view = sample.window_view?;
        let mut seats = self.seat_parents().into_iter();
        seats.find_map(|(seat, parent)| (window_view(parent) == Some(view)).then_some(seat))
    }
}

fn window_view(parent: ParentWindow) -> Option<usize> {
    match parent {
        ParentWindow::AppKit(_) => appkit_window_view(parent),
        ParentWindow::X11(window) => usize::try_from(window).ok(),
        ParentWindow::UiKit(_) => None,
    }
}

#[cfg(target_os = "macos")]
fn appkit_window_view(parent: ParentWindow) -> Option<usize> {
    let ParentWindow::AppKit(view) = parent else {
        return None;
    };
    platform::ScrollMonitor::window_view_of(view)
}

#[cfg(target_os = "macos")]
fn monitor(heard: Heard) -> Option<Box<dyn Any>> {
    match platform::ScrollMonitor::watch(heard) {
        Ok(monitor) => Some(Box::new(monitor)),
        Err(error) => {
            tracing::warn!(%error, "the IDE shell cannot be swiped");
            None
        },
    }
}

#[cfg(not(target_os = "macos"))]
fn appkit_window_view(_: ParentWindow) -> Option<usize> {
    None
}

#[cfg(not(target_os = "macos"))]
fn monitor(heard: Heard) -> Option<Box<dyn Any>> {
    drop(heard);
    None
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use webview::ParentWindow;

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::open_started_shell;

    fn watches(
        shell: &mut ShellView,
        parent: ParentWindow,
    ) -> bool {
        shell.watch_scrolls(parent);
        shell.pane_area.swipes.monitor.is_some()
    }

    #[gpui::test]
    fn nothing_is_watched_for_a_parent_with_no_window_to_match(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        for parent in [ParentWindow::X11(1), ParentWindow::AppKit(0)] {
            let watching = opened
                .shell
                .update(&mut opened.window, |shell, _| watches(shell, parent));
            assert!(!watching, "{parent:?}");
        }
    }
}
