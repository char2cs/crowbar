use std::cell::RefCell;
use std::rc::Rc;

use gpui::{Bounds, Pixels};
use sheet::Frame;
use sidebar::FileKind;

pub(crate) type Frames = Rc<RefCell<Vec<(String, FileKind, Bounds<Pixels>)>>>;

pub(crate) fn frame_of(bounds: Bounds<Pixels>) -> Frame {
    Frame {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn what_is_drawn_and_what_the_phone_is_told_lie_at_the_same_place() {
        let bounds = Bounds::new(point(px(1.0), px(2.0)), size(px(30.0), px(40.0)));
        let frame = frame_of(bounds);
        assert_eq!(
            [frame.x, frame.y, frame.width, frame.height],
            [1.0, 2.0, 30.0, 40.0]
        );
    }
}
