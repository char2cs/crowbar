use gpui::{Context, Pixels, Point, Window};
use sheet::{Answer, HeldRow, Phase};
use stage::{Gesture, Layer, Page, Reach, Touch};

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
        if self.is_covered() {
            self.chosen = None;
            return false;
        }
        let (stage, threads) = (self.stage.read(cx), self.threads.read(cx));
        let (across, along) = match stage.scene(window, cx).page_at(at.x.into()) {
            Some(Page::Threads) => (Reach::default(), threads.reach(at)),
            Some(Page::Code) => self.work.beside.code.read(cx).reach(at, cx),
            _ => (Reach::default(), Reach::default()),
        };
        let touch = Touch {
            across: farther(touch.across, across),
            along: farther(touch.along, along),
            ..touch
        };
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
        if self.is_covered() {
            return None;
        }
        let scene = self.stage.read(cx).scene(window, cx);
        let page = scene.page_at(at.x.into());
        match page? {
            Page::Threads => self.threads.update(cx, |threads, _| threads.row_at(at)),
            Page::Code => self.work.beside.code.read(cx).row_at(at),
            Page::Files => self.work.beside.files.read(cx).row_at(at, cx),
            Page::Thread => None,
        }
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

fn farther(
    one: Reach,
    other: Reach,
) -> Reach {
    Reach {
        before: one.before.max(other.before),
        after: one.after.max(other.after),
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

    #[gpui::test]
    fn a_tab_is_held_and_a_page_is_swiped_away_from_the_code(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, PHONE));
        opened.at_the_desk(|desk, cx| desk.open_file("a.rs", cx));
        opened.settle();
        let tab = opened.part("tab p2").center();
        let found = opened.ear.asked(&format!(
            r#"{{"kind":"findRow","at":{{"x":{},"y":{}}}}}"#,
            f32::from(tab.x),
            f32::from(tab.y)
        ));
        let Some(sheet::Request::Row { row: Some(row) }) = found else {
            panic!("{found:?}");
        };
        assert_eq!((row.id.as_str(), row.movable), ("p2", true));
        assert!(swipe(&mut opened, (300.0, 0.0)));
        assert_eq!(opened.standing().0, Page::Thread);
    }
}
