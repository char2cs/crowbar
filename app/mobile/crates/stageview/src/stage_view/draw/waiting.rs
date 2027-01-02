use std::rc::Rc;

use gpui::{App, Bounds, Div, ParentElement as _, Pixels, Styled as _, Window, canvas, div};

use crate::page::drawing::bar::height;
use crate::stage_view::StageView;

pub(crate) type WaitingRoom = Rc<dyn Fn(Bounds<Pixels>, &mut App)>;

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
