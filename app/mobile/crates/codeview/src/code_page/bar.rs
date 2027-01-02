pub(super) mod row;
pub(super) mod standing;

use std::cell::RefCell;
use std::rc::Rc;

use gpui::{Bounds, Pixels, Point, ScrollHandle};
use protocol::PaneId;
use stage::{Reach, Slide};

use crate::code_page::bar::row::Row;
use crate::workspace::tab::shown::Shown;

pub(super) type Frames = Rc<RefCell<Vec<(PaneId, Bounds<Pixels>)>>>;

#[derive(Default)]
pub(super) struct Bar {
    pub(super) scroll: ScrollHandle,
    pub(super) frames: Frames,
    pub(super) row: Row,
    pub(super) centred: Option<(Shown, usize)>,
    pub(super) slide: Option<Slide>,
    pub(super) is_landing: bool,
}

impl Bar {
    pub(super) fn holds(
        &self,
        at: Point<Pixels>,
    ) -> bool {
        self.scroll.bounds().contains(&at)
    }

    pub(super) fn landed(&mut self) {
        if self.is_landing {
            self.is_landing = false;
            self.centred = None;
        }
    }

    pub(super) fn reach(&self) -> Reach {
        reach_of(&self.scroll)
    }

    pub(super) fn frame_of_tab(
        &self,
        pane: &PaneId,
    ) -> Option<Bounds<Pixels>> {
        let frames = self.frames.borrow();
        let found = frames.iter().find(|(tab, _)| tab == pane);
        found.map(|(_, frame)| *frame)
    }

    pub(super) fn tab_at(
        &self,
        at: Point<Pixels>,
    ) -> Option<(PaneId, Bounds<Pixels>)> {
        let seen = self.scroll.bounds();
        let frames = self.frames.borrow();
        let under =
            |(_, frame): &&(PaneId, Bounds<Pixels>)| seen.contains(&at) && frame.contains(&at);
        frames.iter().find(under).cloned()
    }
}

pub(super) fn reach_of(scroll: &ScrollHandle) -> Reach {
    let gone = -f32::from(scroll.offset().x);
    Reach {
        before: gone.max(0.0),
        after: (f32::from(scroll.max_offset().x) - gone).max(0.0),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn a_bar_that_was_never_drawn_holds_no_finger() {
        let bar = Bar::default();
        let pane = PaneId::new("p1").unwrap();
        let frame = Bounds::new(Point::default(), size(px(90.0), px(44.0)));
        bar.frames.borrow_mut().push((pane, frame));
        let inside = point(px(10.0), px(10.0));
        assert!(!bar.holds(inside));
        assert_eq!(bar.tab_at(inside), None, "it is not on the screen");
        assert_eq!(bar.reach(), Reach::default());
    }
}
