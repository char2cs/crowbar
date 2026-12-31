use std::rc::Rc;

use gpui::{Context, Pixels, SharedString, Window};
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
        if filled.filling.body.web() != filling.body.web() {
            filled.hide_web(cx);
        }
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
        (height, motion): (Pixels, KeyboardMotion),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let edge = self.safe_area(window).bottom;
        let heights = (self.keyboard, height);
        self.keyboard = height;
        for filled in self.slots.values() {
            let by = filled.filling.foot.rise(heights, edge);
            filled.rise(by, motion, cx);
        }
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, TestAppContext, px};

    use super::*;
    use crate::page::drawing::foot::Foot;
    use crate::test_support::opened::{between, open, open_between};
    use crate::test_support::said::Said;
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
        assert_eq!(web.said().last(), Some(&Said::Hide));
    }

    #[gpui::test]
    fn the_keyboard_takes_its_room_from_the_page_in_one_step(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let web = web();
        opened.change(|view, _, cx| view.fill(Page::Thread, web.filling(cx), cx));
        let before = web.places()[0].0.size.height;
        for (height, left) in [(300.0, before - px(300.0)), (0.0, before)] {
            opened.change(|view, window, cx| view.make_room((px(height), MOTION), window, cx));
            assert_eq!(web.risen().unwrap().size.height, left);
        }
    }

    #[gpui::test]
    fn a_page_above_the_edge_gives_the_keyboard_only_what_it_still_needs(cx: &mut TestAppContext) {
        let safe = Edges {
            bottom: px(34.0),
            ..Edges::default()
        };
        let mut opened = open_between(cx, (Page::Code, px(402.0)), safe);
        let web = web();
        opened.change(|view, _, cx| {
            let foot = Foot::AboveTheEdge;
            let filling = web.filling(cx);
            view.fill(Page::Code, Filling { foot, ..filling }, cx);
        });
        let before = web.places()[0].0.size.height;
        for (height, left) in [(300.0, before - px(266.0)), (0.0, before)] {
            opened.change(|view, window, cx| view.make_room((px(height), MOTION), window, cx));
            assert_eq!(web.risen().unwrap().size.height, left);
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

    #[gpui::test]
    fn what_is_told_stands_in_the_middle_between_the_sides(cx: &mut TestAppContext) {
        let mut opened = open_between(cx, (Page::Thread, px(466.0)), between(0.0, 84.0));
        opened.change(|view, _, cx| view.tell(Some("Reconnecting to studio".into()), cx));
        let middle = opened.bounds("notice").center().x;
        assert!((middle - px(191.0)).abs() < px(1.0), "{middle:?}");
    }
}
