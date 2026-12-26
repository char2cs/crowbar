use std::cell::Cell;

use objc2::rc::Retained;
use platform::{ClipShape, HistoryRefusal, PageClip};
use wry::WebView;

use crate::hosted_page::view::{Bounds, Corners, Placement, Visibility};

const SIDES: usize = 4;

pub(crate) struct Page {
    pub(crate) view: WebView,
    pub(crate) clip: PageClip,
    _refusal: Option<Retained<HistoryRefusal>>,
    corners: Cell<Corners>,
    hole: Cell<Option<Bounds>>,
}

impl Page {
    pub(crate) fn new(
        view: WebView,
        clip: PageClip,
        refusal: Option<Retained<HistoryRefusal>>,
    ) -> Self {
        Self {
            view,
            clip,
            _refusal: refusal,
            corners: Cell::default(),
            hole: Cell::default(),
        }
    }

    pub(crate) fn hold(
        &self,
        visibility: Visibility,
    ) {
        match visibility {
            Visibility::Shown => self.clip.show(),
            Visibility::Hidden | Visibility::Covered => self.clip.hide(),
        }
    }

    pub(crate) fn set_hole(
        &self,
        hole: Option<Bounds>,
    ) {
        self.hole.set(hole);
        self.shape();
    }

    pub(crate) fn set_corners(
        &self,
        corners: Corners,
    ) {
        self.corners.set(corners);
        self.shape();
    }

    fn shape(&self) {
        self.clip
            .set_shape(clip_shape(self.corners.get(), self.hole.get()));
    }
}

fn clip_shape(
    corners: Corners,
    hole: Option<Bounds>,
) -> ClipShape {
    let Corners {
        top_left,
        top_right,
        bottom_right,
        bottom_left,
    } = corners;
    ClipShape {
        corners: [top_left, top_right, bottom_right, bottom_left],
        hole: hole.map(frame_of),
    }
}

pub(crate) fn frame_of(bounds: Bounds) -> [f64; SIDES] {
    [bounds.x, bounds.y, bounds.width, bounds.height]
}

pub(crate) fn inside(placement: Placement) -> Bounds {
    let Placement { page, clip, .. } = placement;
    Bounds {
        x: page.x - clip.x,
        y: page.y - clip.y,
        ..page
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_placed_page_sits_where_it_is_from_its_clip_s_corner() {
        let page = Bounds {
            x: 10.0,
            y: 20.0,
            width: 300.0,
            height: 200.0,
        };
        let clip = Bounds {
            x: 40.0,
            y: 25.0,
            width: 270.0,
            height: 195.0,
        };
        let placed = inside(Placement {
            page,
            clip,
            opacity: 1.0,
        });
        assert_eq!(frame_of(placed), [-30.0, -5.0, 300.0, 200.0]);
    }

    #[test]
    fn a_page_fills_its_clip_which_rounds_its_corners_clockwise() {
        let bounds = Bounds {
            x: 3.0,
            y: 4.0,
            width: 5.0,
            height: 6.0,
        };
        let corners = Corners {
            bottom_left: 9.0,
            ..Corners::default()
        };
        let shape = clip_shape(corners, Some(bounds));
        assert_eq!(
            frame_of(inside(Placement::whole(bounds))),
            [0.0, 0.0, 5.0, 6.0]
        );
        assert_eq!(shape.corners, [0.0, 0.0, 0.0, 9.0]);
        assert_eq!(shape.hole, Some([3.0, 4.0, 5.0, 6.0]));
    }
}
