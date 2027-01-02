use gpui::{Context, ScrollHandle, Window, point, px};
use stage::{Slide, Spring};

use crate::stage_view::moves::motion;

#[derive(Debug)]
pub struct Rise {
    list: ScrollHandle,
    slide: Slide,
    left_at: f32,
}

impl Rise {
    pub fn begin<T: 'static>(
        list: ScrollHandle,
        window: &mut Window,
        cx: &Context<'_, T>,
    ) {
        let left_at = f32::from(list.offset().y);
        let mut slide = Slide::resting(left_at, Spring::Page);
        slide.go(0.0, cx.background_executor().now(), motion(cx));
        let rise = Self {
            list,
            slide,
            left_at,
        };
        rise.go_on(window, cx);
    }

    fn go_on<T: 'static>(
        self,
        window: &mut Window,
        cx: &Context<'_, T>,
    ) {
        cx.on_next_frame(window, |_, window, cx| self.lift(window, cx));
    }

    fn lift<T: 'static>(
        mut self,
        window: &mut Window,
        cx: &mut Context<'_, T>,
    ) {
        let found = self.list.offset();
        let is_scrolled_by_another = f32::from(found.y).to_bits() != self.left_at.to_bits();
        if is_scrolled_by_another {
            return;
        }
        let now = cx.background_executor().now();
        self.left_at = self.slide.position(now);
        self.list.set_offset(point(found.x, px(self.left_at)));
        cx.notify();
        if self.slide.is_moving(now) {
            self.go_on(window, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{Empty, TestAppContext, VisualTestContext};

    use super::*;

    const LOW: f32 = -500.0;
    const A_WHILE: Duration = Duration::from_millis(60);
    const LONG: Duration = Duration::from_secs(2);

    fn frame_after(
        cx: &mut VisualTestContext,
        time: Duration,
    ) {
        cx.executor().advance_clock(time);
        cx.update(Window::simulate_next_frame);
    }

    fn end_of(
        cx: &mut TestAppContext,
        elsewhere: Option<f32>,
    ) -> f32 {
        let list = ScrollHandle::new();
        list.set_offset(point(px(0.0), px(LOW)));
        let (view, cx) = cx.add_window_view(|_, _| Empty);
        let rising = list.clone();
        view.update_in(cx, |_, window, cx| Rise::begin(rising, window, cx));
        frame_after(cx, A_WHILE);
        let between = f32::from(list.offset().y);
        assert!(LOW < between && between < 0.0, "{between}");
        list.set_offset(point(px(0.0), px(elsewhere.unwrap_or(between))));
        frame_after(cx, LONG);
        list.offset().y.into()
    }

    #[gpui::test]
    fn a_list_rises_to_its_top_unless_something_else_moves_it(cx: &mut TestAppContext) {
        for (elsewhere, end) in [(None, 0.0), (Some(-450.0), -450.0)] {
            assert_eq!(end_of(cx, elsewhere).to_bits(), f32::to_bits(end));
        }
    }
}
