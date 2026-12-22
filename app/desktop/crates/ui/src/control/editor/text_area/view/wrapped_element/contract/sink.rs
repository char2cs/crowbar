use gpui::{Bounds, Pixels};

use crate::control::editor::text_area::view::layout::Layout;

pub(crate) trait Sink {
    fn record_layout(
        &mut self,
        layout: Layout,
        bounds: Bounds<Pixels>,
        scroll: Pixels,
    );
}
