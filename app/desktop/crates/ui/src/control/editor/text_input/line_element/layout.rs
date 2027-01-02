use gpui::{Bounds, Pixels};

use crate::display::TrackedLine;

pub(crate) trait Layout {
    fn centered(&self) -> bool;
    fn shrinks_hint(&self) -> bool;
    fn record_layout(
        &mut self,
        line: TrackedLine,
        placed: (Bounds<Pixels>, Pixels),
    );
}
