use std::rc::Rc;

use gpui::{App, Div, ParentElement as _, Styled as _, Window, canvas, div};

use crate::page::drawing::bar::height;
use crate::stage_view::StageView;

impl StageView {
    pub(crate) fn waiting_place(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Div> {
        let told = Rc::clone(self.waiting.as_ref()?);
        let safe = self.safe_area(window);
        let width = window.viewport_size().width;
        let measured = canvas(move |room, _, cx| told(room, cx), |_, (), _, _| {}).size_full();
        let room = div()
            .absolute()
            .top(safe.top + height(window, cx))
            .bottom_0()
            .left(width + safe.left)
            .w(width - safe.left - safe.right);
        Some(room.child(measured))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::{Bounds, Edges, TestAppContext, point, px};
    use stage::Page;

    use super::*;
    use crate::test_support::opened::open_between;
    use crate::test_support::web::web;

    #[gpui::test]
    fn the_room_that_waits_is_the_thread_s_own_moved_off_the_screen(cx: &mut TestAppContext) {
        let safe = Edges {
            top: px(59.0),
            bottom: px(34.0),
            ..Edges::default()
        };
        let mut opened = open_between(cx, (Page::Thread, px(402.0)), safe);
        let web = web();
        let told = Rc::new(RefCell::new(None));
        let heard = Rc::clone(&told);
        opened.change(|view, _, cx| {
            view.measure_the_waiting_page(move |room, _| *heard.borrow_mut() = Some(room));
            let filling = web.filling(cx);
            view.fill(Page::Thread, filling, cx);
        });
        let thread = web.places()[0].page;
        let aside = Bounds {
            origin: point(thread.origin.x + px(402.0), thread.origin.y),
            ..thread
        };
        assert_eq!(*told.borrow(), Some(aside));
    }
}
