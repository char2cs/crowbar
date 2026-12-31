use gpui::{Context, Pixels, Point, Window};
use sheet::{Answer, HeldRow, Phase};
use stage::{Gesture, Layer, Page, Touch};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::threads::stroke::Stroke;

impl PhoneView {
    pub fn takes(
        &mut self,
        (touch, at): (Touch, Point<Pixels>),
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> bool {
        if let Some(arrival) = &self.arrival {
            self.chosen = None;
            return arrival.takes_slide(touch.movement, cx);
        }
        let (stage, threads) = (self.stage.read(cx), self.threads.read(cx));
        let along = match stage.scene(window, cx).page_at(at.x.into()) {
            Some(Page::Threads) => threads.reach(at),
            _ => touch.along,
        };
        let touch = Touch { along, ..touch };
        let gesture = stage.gesture((touch, threads.list()), window, cx);
        self.chosen = gesture.filter(|gesture| self.leads_somewhere(*gesture));
        self.chosen.is_some()
    }

    pub fn row_at(
        &self,
        at: Point<Pixels>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<HeldRow> {
        if self.arrival.is_some() {
            return None;
        }
        let scene = self.stage.read(cx).scene(window, cx);
        let page = scene.page_at(at.x.into());
        page.filter(|page| *page == Page::Threads)?;
        self.threads.update(cx, |threads, _| threads.row_at(at))
    }

    pub(crate) fn slide(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let stroke = self.chosen.and_then(|chosen| Stroke::told(chosen, answer));
        let Some(stroke) = stroke else {
            return;
        };
        match stroke.gesture {
            Gesture::NextSpace | Gesture::Search => {
                self.slide_in_the_list(stroke, window, cx);
            },
            _ => self.slide_pages(stroke, window, cx),
        }
        if stroke.is_over() {
            self.chosen = None;
        }
    }

    fn leads_somewhere(
        &self,
        gesture: Gesture,
    ) -> bool {
        gesture != Gesture::Deeper(Layer::Pages) || self.route.thread().is_some()
    }

    fn slide_in_the_list(
        &self,
        stroke: Stroke,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.threads.update(cx, |threads, cx| match stroke.phase {
            Phase::Began => {
                threads.begin(stroke.gesture, cx);
                threads.follow(stroke.moved, cx);
            },
            Phase::Moved => threads.follow(stroke.moved, cx),
            Phase::Ended | Phase::Cancelled => threads.release(stroke.moved, window, cx),
        });
    }

    fn slide_pages(
        &self,
        stroke: Stroke,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let moved = stroke.moved.x.into();
        self.stage.update(cx, |stage, cx| match stroke.phase {
            Phase::Began => {
                stage.begin(stroke.gesture, window, cx);
                stage.follow(moved, window, cx);
            },
            Phase::Moved => stage.follow(moved, window, cx),
            Phase::Ended | Phase::Cancelled => stage.release(moved, window, cx),
        });
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::{Command, ProjectId};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const PHONE: Pixels = px(402.0);

    fn swipe(
        opened: &mut Opened,
        (x, y): (f32, f32),
    ) -> bool {
        let movement = format!(r#""movement":{{"x":{},"y":{}}}"#, x / 10.0, y / 10.0);
        let asked = format!(
            r#"{{"kind":"findSwipe","at":{{"x":200,"y":300}},{movement},"across":{{"before":0,"after":0}},"along":{{"before":0,"after":0}}}}"#
        );
        let begins = opened.ear.asked(&asked) == Some(sheet::Request::Swipe { begins: true });
        for phase in ["began", "moved", "ended"] {
            opened.tell(&format!(
                r#"{{"kind":"slide","at":{{"x":200,"y":300}},"travelled":{{"x":{x},"y":{y}}},"speed":{{"x":{x},"y":{y}}},"phase":"{phase}"}}"#
            ));
        }
        opened.settle();
        begins
    }

    #[gpui::test]
    fn sideways_leads_to_the_next_space(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        assert!(swipe(&mut opened, (-300.0, 0.0)));
        assert!(opened.asked(&Command::SelectProject(ProjectId::from("website"))));
        assert_eq!(opened.left_of("page-threads"), px(0.0), "the page stays");
    }

    #[gpui::test]
    fn down_opens_the_search_and_what_is_found_opens(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        assert!(swipe(&mut opened, (0.0, 200.0)));
        opened.window.simulate_input("spike");
        opened.wait(Duration::from_secs(1));
        opened.press_part("found inv child");
        assert_eq!(opened.route().thread_id(), Some("child"));
    }
}
