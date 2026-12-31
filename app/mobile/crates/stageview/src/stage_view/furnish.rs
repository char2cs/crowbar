use std::rc::Rc;

use gpui::{Context, Pixels, SharedString};
use stage::Page;
use webview::KeyboardMotion;

use crate::page::filling::Filling;
use crate::rail::rail_button::RailButton;
use crate::rail::rail_hosts::RailHosts;
use crate::stage_view::StageView;
use crate::stage_view::draw::cover::Cover;

impl StageView {
    pub fn fill(
        &mut self,
        page: Page,
        filling: Filling,
        cx: &mut Context<'_, Self>,
    ) {
        let filled = self.filled(page, cx);
        filled.hide_web(cx);
        filled.filling = filling;
        cx.notify();
    }

    pub fn show_hosts(
        &mut self,
        hosts: RailHosts,
        cx: &mut Context<'_, Self>,
    ) {
        if self.hosts != hosts {
            self.hosts = hosts;
            cx.notify();
        }
    }

    pub fn offer(
        &mut self,
        buttons: Vec<RailButton>,
        cx: &mut Context<'_, Self>,
    ) {
        self.buttons = buttons;
        cx.notify();
    }

    pub fn cover(
        &mut self,
        cover: Option<Rc<dyn Cover>>,
        cx: &mut Context<'_, Self>,
    ) {
        self.cover = cover;
        cx.notify();
    }

    pub fn tell(
        &mut self,
        notice: Option<SharedString>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.notice != notice {
            self.notice = notice;
            cx.notify();
        }
    }

    pub fn make_room(
        &mut self,
        height: Pixels,
        motion: KeyboardMotion,
        cx: &mut Context<'_, Self>,
    ) {
        let by = f64::from(height - self.keyboard);
        self.keyboard = height;
        for filled in self.slots.values() {
            filled.rise(by, motion, cx);
        }
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use webview::{Call, Visibility};

    use super::*;
    use crate::test_support::opened::open;
    use crate::test_support::web::web;

    const MOTION: KeyboardMotion = KeyboardMotion {
        seconds: 0.25,
        curve: 7,
    };

    #[gpui::test]
    fn a_web_page_that_is_replaced_goes(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let web = web();
        opened.change(|view, _, cx| view.fill(Page::Thread, web.filling(cx), cx));
        opened.change(|view, _, cx| view.fill(Page::Thread, Filling::default(), cx));
        let shown = web.visibilities();
        assert_eq!(shown, [Visibility::Shown, Visibility::Hidden]);
    }

    #[gpui::test]
    fn the_keyboard_takes_its_room_from_the_page_in_one_step(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let web = web();
        opened.change(|view, _, cx| view.fill(Page::Thread, web.filling(cx), cx));
        let before = web.placement().unwrap().page.height;
        for (height, left) in [(300.0, before - 300.0), (0.0, before)] {
            opened.change(|view, _, cx| view.make_room(px(height), MOTION, cx));
            let calls = web.mock.calls();
            let last = calls.last();
            assert!(
                matches!(last, Some(Call::PlaceWithKeyboard { .. })),
                "{last:?}"
            );
            assert_eq!(web.placement().unwrap().page.height, left);
        }
    }

    #[gpui::test]
    fn what_is_told_stands_above_the_page(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let before = opened.bounds("title-thread").top();
        opened.change(|view, _, cx| view.tell(Some("Reconnecting to studio".into()), cx));
        let title = opened.bounds("title-thread").top();
        assert!(opened.bounds("notice").bottom() <= title);
        opened.change(|view, _, cx| view.tell(None, cx));
        assert_eq!(opened.bounds("title-thread").top(), before);
    }
}
