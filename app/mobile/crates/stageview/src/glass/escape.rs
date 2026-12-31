use gpui::{Context, Window};
use stage::Page;

use crate::page::body::Body;
use crate::stage_view::StageView;

impl StageView {
    pub fn escape(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(cover) = self.shown_cover() {
            return cover.leave(cx);
        }
        if self.stage().shows_strip() {
            return self.shut_strip(window, cx);
        }
        let before = self.stage().opened();
        self.go_back(window, cx);
        if self.stage().opened() == before {
            self.leave_the_folder(cx);
        }
    }

    fn leave_the_folder(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let level = self.stage().level();
        let body = self.filling_of(Page::Threads).map(|filling| &filling.body);
        let Some(Body::Levels(levels)) = body.filter(|_| level > 0).cloned() else {
            return;
        };
        let back = levels.leading(level, cx);
        levels.press(&back.id, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::test_support::list::List;
    use crate::test_support::opened::open;

    #[gpui::test]
    fn escape_leads_one_step_back_wherever_one_stands(cx: &mut TestAppContext) {
        type Case<'a> = ((Page, f32, u16), Page, &'a [&'a str]);
        const CASES: [Case<'_>; 6] = [
            ((Page::Files, 402.0, 0), Page::Code, &[]),
            ((Page::Code, 402.0, 0), Page::Thread, &[]),
            ((Page::Threads, 402.0, 0), Page::Threads, &[]),
            ((Page::Threads, 402.0, 2), Page::Threads, &["way-2"]),
            ((Page::Files, 1210.0, 1), Page::Code, &[]),
            ((Page::Thread, 1210.0, 1), Page::Thread, &["way-1"]),
        ];
        for ((page, width, level), now, pressed) in CASES {
            let mut opened = open(cx, (page, px(width)));
            let list = opened.window.update(|_, cx| List::new(cx));
            opened.change(|view, _, cx| view.fill(Page::Threads, list.filling(), cx));
            opened.settle(|view, window, cx| view.open_level(level, window, cx));
            opened.settle(|view, window, cx| view.escape(window, cx));
            assert_eq!(opened.stage().opened(), now, "{page:?} at {width}");
            let heard = opened.window.update(|_, cx| list.pressed(cx));
            assert_eq!(heard, pressed, "{page:?} at {width}");
        }
    }

    #[gpui::test]
    fn escape_shuts_the_hosts_first(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(1210.0)));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        opened.settle(|view, window, cx| view.escape(window, cx));
        assert!(!opened.stage().shows_strip());
        assert_eq!(opened.stage().opened(), Page::Thread);
    }
}
