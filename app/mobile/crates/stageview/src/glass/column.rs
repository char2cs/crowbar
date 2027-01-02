use gpui::{App, Window};
use sheet::Frame;
use stage::Page;

use crate::page::drawing::bar::end_of_the_bar;
use crate::stage_view::StageView;
use crate::stage_view::draw::seen::Seen;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Column {
    pub room: Frame,
    pub seen: Frame,
    pub round: (f32, f32),
}

impl Column {
    #[must_use]
    pub fn under(
        self,
        y: f32,
    ) -> Self {
        let bottom = self.room.y + self.room.height;
        let room = Frame {
            y,
            height: bottom - y,
            ..self.room
        };
        Self { room, ..self }
    }

    #[must_use]
    pub fn up_to(
        self,
        x: f32,
    ) -> Self {
        let width = self.room.width.min(x - self.room.x);
        let room = Frame { width, ..self.room };
        Self { room, ..self }
    }
}

impl StageView {
    #[must_use]
    pub fn column(
        &self,
        page: Page,
        window: &Window,
        cx: &App,
    ) -> Option<Column> {
        if self.is_covered() {
            return None;
        }
        let screen = window.viewport_size();
        let (width, height) = (screen.width.into(), screen.height.into());
        let seen = Seen::from_bottom_to_top(&self.scene(window, cx), width);
        let seen = seen.into_iter().find(|seen| seen.page == page)?;
        let (from, to) = seen.body;
        let round = seen.round;
        let under = f32::from(self.top(window)) + end_of_the_bar(window, cx);
        let room = Frame {
            x: seen.x + seen.sides.left,
            y: under,
            width: seen.width - seen.sides.left - seen.sides.right,
            height: height - under,
        };
        let seen = Frame {
            x: from,
            y: 0.0,
            width: to - from,
            height,
        };
        (seen.width > 0.0).then_some(Column { room, seen, round })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use ui::Theme;

    use super::*;
    use crate::test_support::opened::{between, open, open_between};

    fn column(
        opened: &mut crate::test_support::opened::Opened,
        page: Page,
    ) -> Option<Column> {
        let mut found = None;
        opened.change(|view, window, cx| found = view.column(page, window, cx));
        found
    }

    #[gpui::test]
    fn a_page_out_of_sight_has_no_column(cx: &mut TestAppContext) {
        for (shown, width, is_seen) in [
            (Page::Threads, 402.0, true),
            (Page::Thread, 402.0, false),
            (Page::Thread, 1210.0, true),
        ] {
            let mut opened = open(cx, (shown, px(width)));
            let found = column(&mut opened, Page::Threads);
            assert_eq!(found.is_some(), is_seen, "{shown:?} {width}");
        }
    }

    #[gpui::test]
    fn a_column_begins_under_the_buttons_and_stands_between_the_sides(cx: &mut TestAppContext) {
        let mut opened = open_between(cx, (Page::Threads, px(466.0)), between(0.0, 84.0));
        for (scale, under) in [(1.0, 50.0), (3.0, 162.0)] {
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_text_scale(scale).install(cx));
            opened.draw();
            let room = column(&mut opened, Page::Threads).unwrap().room;
            assert_eq!((room.x, room.y, room.width), (0.0, under, 382.0));
            assert_eq!(room.y + room.height, 874.0);
            let under = column(&mut opened, Page::Threads)
                .unwrap()
                .under(200.0)
                .room;
            assert_eq!((under.y, under.height), (200.0, 674.0));
        }
    }
}
