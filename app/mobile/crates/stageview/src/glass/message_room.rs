use gpui::{App, Window};
use sheet::Frame;
use stage::Page;

use crate::glass::header_place::SIDE;
use crate::page::drawing::bar::middle_of_the_bar;
use crate::stage_view::StageView;

impl StageView {
    #[must_use]
    pub fn message_room(
        &self,
        about: Page,
        window: &Window,
        cx: &App,
    ) -> (Option<Page>, Frame) {
        let opened = self.stage().opened();
        if self.is_covered() {
            return (None, self.whole(opened, window, cx));
        }
        if self.stage().shows_one_page() {
            return (Some(opened), self.whole(opened, window, cx));
        }
        let of = |page| Some((Some(page), self.column(page, window, cx)?.room));
        let room = of(about).or_else(|| of(opened));
        room.unwrap_or_else(|| (Some(opened), self.whole(opened, window, cx)))
    }

    fn whole(
        &self,
        page: Page,
        window: &Window,
        cx: &App,
    ) -> Frame {
        let (screen, safe) = (window.viewport_size(), self.safe_area(window));
        let middle = f32::from(self.top(window)) + middle_of_the_bar(page, window, cx);
        let under = middle + SIDE / 2.0;
        Frame {
            x: safe.left.into(),
            y: under,
            width: (screen.width - safe.left - safe.right).into(),
            height: f32::from(screen.height) - under,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::test_support::opened::{between, open_between};

    #[gpui::test]
    fn a_message_has_the_column_it_is_about_or_the_page_in_front(cx: &mut TestAppContext) {
        for (shown, width, about, found) in [
            (Page::Thread, 402.0, Page::Threads, Page::Thread),
            (Page::Threads, 402.0, Page::Code, Page::Threads),
            (Page::Thread, 1210.0, Page::Threads, Page::Threads),
            (Page::Thread, 1210.0, Page::Files, Page::Thread),
        ] {
            let mut opened = open_between(cx, (shown, px(width)), between(0.0, 0.0));
            let mut room = None;
            opened.change(|view, window, cx| room = Some(view.message_room(about, window, cx)));
            let (page, frame) = room.unwrap();
            assert_eq!(page, Some(found), "{shown:?} {width} {about:?}");
            assert_eq!(frame.width < width, width > 402.0, "{frame:?}");
        }
    }
}
