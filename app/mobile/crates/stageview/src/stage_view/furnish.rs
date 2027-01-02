use std::rc::Rc;

use gpui::{App, Bounds, Context, Pixels, Window};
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

    pub fn measure_the_waiting_page(
        &mut self,
        told: impl Fn(Bounds<Pixels>, &mut App) + 'static,
    ) {
        self.waiting = Some(Rc::new(told));
    }

    pub fn make_room(
        &mut self,
        (height, motion): (Pixels, KeyboardMotion),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let edge = self.safe_area(window).bottom;
        self.keyboard = height;
        for filled in self.slots.values() {
            let covered = filled.filling.foot.covered(height, edge);
            filled.rise(covered, motion, cx);
        }
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::{Edges, TestAppContext, point, px};

    use super::*;
    use crate::page::drawing::foot::Foot;
    use crate::test_support::opened::{open, open_between};
    use crate::test_support::said::Said;
    use crate::test_support::web::web;

    const MOTION: KeyboardMotion = KeyboardMotion {
        seconds: 0.25,
        curve: 7,
    };

    #[gpui::test]
    fn the_room_that_waits_is_the_thread_s_own_moved_off_the_screen(cx: &mut TestAppContext) {
        let safe = Edges {
            top: px(59.0),
            bottom: px(34.0),
            ..Edges::default()
        };
        let mut opened = open_between(cx, (Page::Thread, px(402.0)), safe);
        let web = web();
        let told = Rc::new(RefCell::new(None));
        let heard = Rc::clone(&told);
        opened.change(|view, _, cx| {
            view.measure_the_waiting_page(move |room, _| *heard.borrow_mut() = Some(room));
            let filling = web.filling(cx);
            view.fill(Page::Thread, filling, cx);
        });
        let thread = web.places()[0].page;
        let aside = Bounds {
            origin: point(thread.origin.x + px(402.0), thread.origin.y),
            ..thread
        };
        assert_eq!(*told.borrow(), Some(aside));
    }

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
        let before = web.places()[0].page.size.height;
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
        let before = web.places()[0].page.size.height;
        for (height, left) in [(300.0, before - px(266.0)), (0.0, before)] {
            opened.change(|view, window, cx| view.make_room((px(height), MOTION), window, cx));
            assert_eq!(web.risen().unwrap().size.height, left);
        }
    }
}
