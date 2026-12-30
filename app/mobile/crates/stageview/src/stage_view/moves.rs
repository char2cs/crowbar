use gpui::{App, Context, Window};
use stage::{Gesture, List, Moment, Motion, Page, Stage, Touch};
use ui::Fingertip;

use crate::page::spot::Spot;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

impl StageView {
    #[must_use]
    pub fn gesture(
        &self,
        (touch, list): (Touch, List),
        window: &Window,
        cx: &App,
    ) -> Option<Gesture> {
        if self.cover.is_some() {
            return None;
        }
        self.stage.gesture(touch, list, moment(window, cx))
    }

    pub fn begin(
        &mut self,
        gesture: Gesture,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        Fingertip::lift(cx);
        self.shift((window, cx), |stage, moment| stage.begin(gesture, moment));
    }

    pub fn follow(
        &mut self,
        travelled: f32,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), |stage, moment| {
            stage.follow(travelled, moment);
        });
    }

    pub fn release(
        &mut self,
        speed: f32,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), |stage, moment| stage.release(speed, moment));
    }

    pub fn open(
        &mut self,
        page: Page,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), |stage, moment| {
            stage.shut_strip(moment);
            stage.open(page, moment);
        });
    }

    pub fn open_level(
        &mut self,
        level: u16,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), |stage, moment| {
            stage.open_level(level, moment);
        });
    }

    pub(crate) fn open_strip(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), Stage::open_strip);
    }

    pub(crate) fn shut_strip(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), Stage::shut_strip);
    }

    pub(crate) fn go_back(
        &mut self,
        spot: Spot,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.shift((window, cx), |stage, moment| match spot {
            Spot::Level(level) => stage.open_level(level.saturating_sub(1), moment),
            _ => stage.go_back(moment),
        });
    }

    fn shift(
        &mut self,
        (window, cx): (&Window, &mut Context<'_, Self>),
        change: impl FnOnce(&mut Stage, Moment),
    ) {
        let before = (self.stage.opened(), self.stage.level());
        change(&mut self.stage, moment(window, cx));
        if before != (self.stage.opened(), self.stage.level()) {
            cx.emit(StageEvent::Moved);
        }
        cx.notify();
    }
}

pub(crate) fn moment(
    window: &Window,
    cx: &App,
) -> Moment {
    Moment {
        now: cx.background_executor().now(),
        width: window.viewport_size().width.into(),
        motion: motion(cx),
    }
}

fn motion(cx: &App) -> Motion {
    if ui::Motion::of(cx).is_reduced() {
        return Motion::Reduced;
    }
    Motion::Full
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{Modifiers, TestAppContext, px};
    use stage::{Layer, PagePlace, Scene};

    use super::*;
    use crate::test_support::opened::{Opened, open};

    const PHONE: f32 = 402.0;
    const CLOSE: f32 = 0.6;
    const WIDTHS: [u16; 9] = [320, 402, 440, 679, 680, 834, 1024, 1210, 1376];

    fn left_of(
        opened: &mut Opened,
        page: &'static str,
    ) -> f32 {
        opened.bounds(page).origin.x.into()
    }

    #[gpui::test]
    fn the_pages_stand_where_the_stage_says_at_every_width(cx: &mut TestAppContext) {
        let cases = WIDTHS
            .into_iter()
            .flat_map(|width| Page::ALL.map(|page| (f32::from(width), page)));
        for (width, page) in cases {
            let mut opened = open(cx, (page, px(width)));
            let scene = scene(&mut opened);
            let is_there = scene.visible().all(|place| stands_at(*place, &mut opened));
            assert!(is_there, "{page:?} at {width}: {scene:?}");
        }
    }

    fn stands_at(
        place: PagePlace,
        opened: &mut Opened,
    ) -> bool {
        let found = opened.bounds(page_name(place.page));
        let left = f32::from(found.left()) - place.x;
        let width = f32::from(found.size.width) - place.width;
        left.abs() < CLOSE && width.abs() < CLOSE
    }

    fn scene(opened: &mut Opened) -> Scene {
        let view = opened.view.clone();
        let scene = |window: &mut Window, cx: &mut App| view.read(cx).scene(window, cx);
        opened.window.update(scene)
    }

    fn page_name(page: Page) -> &'static str {
        match page {
            Page::Threads => "page-threads-0",
            Page::Thread => "page-thread",
            Page::Code => "page-code",
            Page::Files => "page-files",
        }
    }

    #[gpui::test]
    fn a_slide_in_the_middle_of_another_goes_on_from_where_it_is(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(PHONE)));
        opened.change(|view, window, cx| view.open(Page::Thread, window, cx));
        opened.wait(Duration::from_millis(90));
        let before = left_of(&mut opened, "page-thread");
        assert!(before > 1.0 && before < PHONE, "on its way: {before}");
        opened.change(|view, window, cx| {
            view.begin(Gesture::Back(Layer::Pages), window, cx);
        });
        let held = left_of(&mut opened, "page-thread");
        assert!((held - before).abs() < 1.0, "caught: {before} {held}");
        opened.change(|view, window, cx| view.follow(20.0, window, cx));
        let pulled = left_of(&mut opened, "page-thread");
        assert!((pulled - held - 20.0).abs() < 1.0, "{held} {pulled}");
        opened.change(|view, window, cx| view.open(Page::Code, window, cx));
        let turned = left_of(&mut opened, "page-thread");
        assert!((turned - pulled).abs() < 1.0, "{pulled} {turned}");
    }

    #[gpui::test]
    fn the_buttons_lead_back_and_to_the_hosts(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(PHONE)));
        for (button, now) in [("back-code", Page::Thread), ("back-thread", Page::Threads)] {
            opened.press(button);
            assert_eq!(opened.stage().opened(), now, "{button}");
        }
        assert_eq!(opened.heard(), [StageEvent::Moved, StageEvent::Moved]);
        opened.press("hosts-threads-0");
        assert!(opened.stage().shows_strip());
        assert_eq!(left_of(&mut opened, "page-threads-0"), 88.0);
        opened.press("shut-strip");
        assert!(!opened.stage().shows_strip());
        assert_eq!(opened.heard(), [], "no page was opened");
    }

    #[gpui::test]
    fn the_strip_of_code_beside_the_files_leads_back_to_it(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Files, px(PHONE)));
        let at = gpui::point(px(25.0), px(400.0));
        opened.window.simulate_click(at, Modifiers::none());
        assert_eq!(opened.stage().opened(), Page::Code);
    }
}
