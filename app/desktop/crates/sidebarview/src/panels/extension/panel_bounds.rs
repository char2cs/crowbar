use std::cell::Cell;
use std::rc::Rc;

use gpui::{Bounds, Pixels};

#[derive(Debug, Clone, Default)]
pub(crate) struct PanelBounds(Rc<Cell<Option<Bounds<Pixels>>>>);

impl PanelBounds {
    pub(crate) fn place(
        &self,
        bounds: Bounds<Pixels>,
    ) {
        self.0.set(Some(bounds));
    }

    pub(crate) fn last(&self) -> Option<Bounds<Pixels>> {
        self.0.get()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn a_clone_reads_what_the_painting_placed() {
        let bounds = PanelBounds::default();
        let reader = bounds.clone();
        assert_eq!(reader.last(), None);
        let placed = Bounds::new(point(px(1.0), px(2.0)), size(px(3.0), px(4.0)));
        bounds.place(placed);
        assert_eq!(reader.last(), Some(placed));
    }
}
