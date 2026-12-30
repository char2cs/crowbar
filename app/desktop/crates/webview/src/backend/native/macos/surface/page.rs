use std::cell::Cell;

use objc2::rc::Retained;
use platform::{ClipShape, HistoryRefusal, PageClip};
use wry::WebView;

use crate::hosted_page::view::{Bounds, Corners, Visibility};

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
        hole: hole.map(Bounds::sides),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::hosted_page::view::Placement;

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
            Placement::whole(bounds).page_in_clip().sides(),
            [0.0, 0.0, 5.0, 6.0]
        );
        assert_eq!(shape.corners, [0.0, 0.0, 0.0, 9.0]);
        assert_eq!(shape.hole, Some([3.0, 4.0, 5.0, 6.0]));
    }
}
