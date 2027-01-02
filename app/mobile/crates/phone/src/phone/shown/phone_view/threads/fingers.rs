use gpui::{Context, Pixels, Point, Window};
use sheet::{Answer, DropOperation, HeldRow, Phase, Request};
use stage::{Gesture, Layer, Page, Reach, Touch};
use ui::Fingertip;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::threads::stroke::Stroke;
use crate::phone::swift::heard::touches::point;

impl PhoneView {
    pub fn takes(
        &mut self,
        (touch, at): (Touch, Point<Pixels>),
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> bool {
        let taken = self.shown_arrival(cx);
        if let Some(taken) = taken.map(|arrival| arrival.takes_slide(touch.movement, cx)) {
            self.chosen = None;
            return taken;
        }
        if self.is_covered(cx) || self.is_carrying(cx) {
            self.chosen = None;
            return false;
        }
        let (stage, threads) = (self.stage.read(cx), self.threads.read(cx));
        let page = stage.scene(window, cx).page_at(at.x.into());
        if page == Some(Page::Threads) && threads.is_card_raised() {
            self.chosen = None;
            return false;
        }
        let (across, along) = match page {
            Some(Page::Threads) => (Reach::default(), threads.reach()),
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
        if self.is_covered(cx) || self.is_carrying(cx) {
            return None;
        }
        let row = self
            .host_at(at, cx)
            .or_else(|| self.page_row_at(at, window, cx));
        if row.is_some() {
            Fingertip::lift(cx);
        }
        row
    }

    pub(crate) fn running_row(
        &self,
        row: &str,
        frame: sheet::Frame,
        cx: &mut Context<'_, Self>,
    ) -> Option<HeldRow> {
        if self.is_covered(cx) || self.is_carrying(cx) {
            return None;
        }
        self.threads
            .update(cx, |threads, _| threads.running_row(row, frame))
    }

    fn page_row_at(
        &self,
        at: Point<Pixels>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<HeldRow> {
        let scene = self.stage.read(cx).scene(window, cx);
        match scene.page_at(at.x.into())? {
            Page::Threads => self.threads.update(cx, |threads, _| threads.row_at(at)),
            Page::Code => self.work.beside.code.read(cx).row_at(at, cx),
            Page::Files => self.work.beside.files.read(cx).row_at(at, cx),
            Page::Thread => None,
        }
    }

    fn is_carrying(
        &self,
        cx: &gpui::App,
    ) -> bool {
        let beside = &self.work.beside;
        let is_page = beside.code.read(cx).is_carrying() || beside.files.read(cx).is_carrying();
        is_page || self.threads.read(cx).is_carrying()
    }

    pub(crate) fn carry(
        &mut self,
        row: &str,
        (at, phase): (sheet::Point, Phase),
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let told = (point(at), phase);
        let listed = self
            .threads
            .update(cx, |threads, cx| threads.carry(row, told, cx));
        let code = self.work.beside.code.clone();
        let tabbed = || code.update(cx, |code, cx| code.carry(row, told, cx));
        let taken = listed.or_else(tabbed);
        let files = self.work.beside.files.clone();
        let filed = || files.update(cx, |files, cx| files.carry(row, told, cx));
        taken.or_else(filed).unwrap_or(Request::Drop {
            operation: DropOperation::Cancel,
            frame: None,
        })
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
    use gpui::{TestAppContext, px};
    use sidebar::{Command, ProjectId};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const PHONE: Pixels = px(402.0);

    #[gpui::test]
    fn sideways_leads_to_the_next_space(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        assert!(opened.swipe((-300.0, 0.0)));
        assert!(opened.asked(&Command::SelectProject(ProjectId::from("website"))));
        assert_eq!(opened.left_of("page-threads"), px(0.0), "the page stays");
    }

    #[gpui::test]
    fn a_finger_that_carries_a_row_slides_nothing(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let at = opened.part("row inv demo").center();
        let began = format!(
            r#"{{"kind":"carry","row":"row inv demo","at":{{"x":{},"y":{}}},"phase":"began"}}"#,
            f32::from(at.x),
            f32::from(at.y)
        );
        opened.tell(&began);
        for way in [(-300.0, 0.0), (0.0, 300.0), (300.0, 0.0)] {
            assert!(!opened.swipe(way), "{way:?}");
        }
    }

    #[gpui::test]
    fn a_tab_that_ios_takes_from_the_finger_is_not_pressed_any_more(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, PHONE));
        opened.at_the_desk(|desk, cx| {
            desk.open_file("a.rs", cx);
            desk.open_file("b.rs", cx);
        });
        opened.settle();
        let at = opened.part("tab p2").center();
        let resting = opened.layers_at(at);
        opened.rest_a_finger(at);
        assert!(opened.layers_at(at) > resting, "it is pressed");
        let (x, y) = (f32::from(at.x), f32::from(at.y));
        let asked = format!(r#"{{"kind":"findRow","at":{{"x":{x},"y":{y}}}}}"#);
        assert!(matches!(
            opened.ear.asked(&asked),
            Some(Request::Row { row: Some(_) })
        ));
        opened.settle();
        assert_eq!(opened.layers_at(at), resting);
    }

    #[gpui::test]
    fn while_a_row_is_carried_no_row_has_a_menu_and_a_tap_still_opens(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.press_part("row inv demo");
        let rows = opened.ids_of("row inv");
        let held = rows.iter().rfind(|id| !id.ends_with("folder"));
        let held = held.expect("a thread").clone();
        let at = opened.part(&held).center();
        let finger = format!(r#""x":{},"y":{}"#, f32::from(at.x), f32::from(at.y));
        let other = opened.part("row inv folder").center();
        let find = format!(
            r#"{{"kind":"findRow","at":{{"x":{},"y":{}}}}}"#,
            f32::from(other.x),
            f32::from(other.y)
        );
        let has_menu = |opened: &Opened| match opened.ear.asked(&find) {
            Some(Request::Row { row }) => row.is_some(),
            other => panic!("an answer: {other:?}"),
        };
        assert!(has_menu(&opened));
        opened.tell(&format!(
            r#"{{"kind":"carry","row":"{held}","at":{{{finger}}},"phase":"began"}}"#
        ));
        assert!(!has_menu(&opened), "a second finger's touch opens no menu");
        opened.press_part("row inv folder");
        assert_eq!(opened.standing().1, 2, "the tap opens the folder");
    }

    #[gpui::test]
    fn a_file_is_taken_by_the_finger_on_the_files_page(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, PHONE));
        for button in ["open-code-thread", "open-files-code"] {
            opened.press(button);
            opened.settle();
        }
        let rows = opened.ids_of("file ");
        let (row, other) = (&rows[0], &rows[1]);
        let at = opened.part(row).center();
        let at = format!(
            r#""at":{{"x":{},"y":{}}}"#,
            f32::from(at.x),
            f32::from(at.y)
        );
        let find = format!(r#"{{"kind":"findRow",{at}}}"#);
        let Some(Request::Row { row: Some(held) }) = opened.ear.asked(&find) else {
            panic!("no row at {at}");
        };
        assert_eq!((&held.id, held.movable), (row, true));
        for (phase, is_free) in [("began", false), ("cancelled", true)] {
            let told = format!(r#"{{"kind":"carry","row":"{other}",{at},"phase":"{phase}"}}"#);
            assert!(opened.ear.asked(&told).is_some());
            let found = opened.ear.asked(&find);
            let is_found = matches!(found, Some(Request::Row { row: Some(_) }));
            assert_eq!(is_found, is_free, "{phase}");
        }
    }

    #[gpui::test]
    fn down_opens_the_search_and_what_is_found_opens(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        opened.search("spike");
        opened.open_the_found_thread();
        assert_eq!(opened.route().thread_id(), Some("child"));
    }

    #[gpui::test]
    fn beside_the_open_hosts_a_pull_does_nothing_and_a_swipe_or_a_tap_shuts_them(
        cx: &mut TestAppContext
    ) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let resting = opened.left_of("page-threads");
        let ways: [fn(&mut Opened); 2] = [
            |opened| assert!(opened.swipe((-300.0, 0.0))),
            |opened| opened.press("shut-strip"),
        ];
        for shut in ways {
            assert!(opened.swipe((300.0, 0.0)));
            assert!(opened.left_of("page-threads") > resting);
            assert!(!opened.swipe((0.0, 200.0)));
            let focused = opened.window.update(|window, cx| window.focused(cx));
            assert!(focused.is_none(), "no search waits for words");
            shut(&mut opened);
            opened.settle();
            assert_eq!(opened.left_of("page-threads"), resting);
        }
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
        let Some(Request::Row { row: Some(row) }) = found else {
            panic!("{found:?}");
        };
        assert_eq!((row.id.as_str(), row.movable), ("p2", true));
        assert!(opened.swipe((300.0, 0.0)));
        assert_eq!(opened.standing().0, Page::Thread);
    }
}
