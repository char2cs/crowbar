use std::cell::RefCell;
use std::rc::Rc;

use gpui::{Bounds, IntoElement, Pixels, Point, Styled as _, canvas};
use sidebar::HostId;

type Seen = Vec<(HostId, Bounds<Pixels>)>;

#[derive(Debug, Clone, Default)]
pub(crate) struct HostFrames {
    seen: Rc<RefCell<Seen>>,
}

impl HostFrames {
    pub(crate) fn forget(&self) {
        self.seen.borrow_mut().clear();
    }

    pub(super) fn note(
        &self,
        host: HostId,
    ) -> impl IntoElement + use<> {
        let seen = Rc::clone(&self.seen);
        canvas(
            move |frame, window, _| {
                let frame = frame.intersect(&window.content_mask().bounds);
                seen.borrow_mut().push((host, frame));
            },
            |_, (), _, _| {},
        )
        .absolute()
        .inset_0()
    }

    pub(crate) fn under(
        &self,
        at: Point<Pixels>,
    ) -> Option<(HostId, Bounds<Pixels>)> {
        let seen = self.seen.borrow();
        seen.iter().find(|(_, frame)| frame.contains(&at)).cloned()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use crate::test_support::opened::open;

    #[gpui::test]
    fn a_host_is_found_under_the_finger_only_while_the_strip_is_open(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(402.0)));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        let laptop = opened.bounds("laptop");
        let found = opened.host_at(laptop.center());
        let found = found.map(|(host, frame)| (host.as_str().to_owned(), frame));
        assert_eq!(found, Some(("laptop".to_owned(), laptop)));
        opened.settle(|view, window, cx| view.shut_strip(window, cx));
        assert_eq!(opened.host_at(laptop.center()), None);
    }
}
