use gpui::{Bounds, Pixels, Point};

use sidebar::RowId;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct DragPoint {
    pub(crate) subject: RowId,
    pub(crate) target: RowId,
    pub(crate) bounds: Bounds<Pixels>,
    pub(crate) at: Point<Pixels>,
}

impl DragPoint {
    pub(crate) fn ratio(&self) -> Option<f32> {
        let height = f32::from(self.bounds.size.height);
        let down = f32::from(self.at.y - self.bounds.origin.y);
        (height > 0.0).then(|| down / height)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    fn over_a_row_of(height: f32) -> DragPoint {
        DragPoint {
            subject: RowId::from("a"),
            target: RowId::from("b"),
            bounds: Bounds::new(point(px(0.0), px(100.0)), size(px(200.0), px(height))),
            at: point(px(10.0), px(118.0)),
        }
    }

    #[test]
    fn the_share_of_a_row_above_the_pointer_needs_a_row_with_a_height() {
        for (height, wanted) in [(36.0, Some(0.5)), (0.0, None)] {
            assert_eq!(over_a_row_of(height).ratio(), wanted, "{height}");
        }
    }
}
