mod control;
pub(super) mod page_life;
mod stage;
mod surface;

use std::sync::Arc;

use platform::{PageFrame, PagePlace};
use wry::WebView;

use crate::backend::native::ios::page::page_life::PageLife;
use crate::error::Result;
use crate::hosted_page::view::{Corners, Kind, Placement, Visibility};

const CORNERS: usize = 4;

pub(super) struct Page {
    pub(super) view: WebView,
    pub(super) frame: PageFrame,
    pub(super) kind: Kind,
    pub(super) life: Arc<PageLife>,
}

impl Page {
    pub(super) fn hold(
        &self,
        visibility: Visibility,
    ) {
        match visibility {
            Visibility::Shown => {
                self.life.show();
                self.frame.show();
            },
            Visibility::Hidden | Visibility::Covered => {
                self.life.hide();
                self.frame.hide();
            },
        }
    }

    pub(super) fn load_when_due(&self) -> Result<()> {
        if !self.life.is_due() {
            return Ok(());
        }
        self.life.begin();
        Ok(self.view.reload()?)
    }
}

pub(super) fn place_of(placement: Placement) -> PagePlace {
    PagePlace {
        seen: placement.clip.sides(),
        page: placement.page_in_clip().sides(),
    }
}

pub(super) fn clockwise(corners: Corners) -> [f64; CORNERS] {
    let Corners {
        top_left,
        top_right,
        bottom_right,
        bottom_left,
    } = corners;
    [top_left, top_right, bottom_right, bottom_left]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::hosted_page::view::Bounds;

    #[test]
    fn a_page_that_slides_under_another_stays_where_it_was_drawn() {
        let page = Bounds {
            x: -98.0,
            y: 116.0,
            width: 393.0,
            height: 700.0,
        };
        let clip = Bounds {
            x: 0.0,
            width: 120.0,
            ..page
        };
        let place = place_of(Placement {
            page,
            clip,
            opacity: 1.0,
        });
        let want = PagePlace {
            seen: [0.0, 116.0, 120.0, 700.0],
            page: [-98.0, 0.0, 393.0, 700.0],
        };
        assert_eq!(place, want);
    }

    #[test]
    fn corners_are_named_clockwise_from_the_top_left() {
        let corners = Corners {
            top_left: 1.0,
            top_right: 2.0,
            bottom_right: 3.0,
            bottom_left: 4.0,
        };
        assert_eq!(clockwise(corners), [1.0, 2.0, 3.0, 4.0]);
    }
}
