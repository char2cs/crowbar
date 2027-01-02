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
