use std::rc::Rc;

use gpui::{App, Window};
use sheet::{Frame, Request, Running, RunningPlace};
use stage::Page;
use ui::{Surface, Theme};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::look::color;

impl PhoneView {
    pub(crate) fn say_running(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let running = self.threads.read(cx).running();
        let card = running.zip(self.place_of_the_card(window, cx));
        let Some((running, place)) = card else {
            return self.place_the_card(Request::HideRunning);
        };
        self.say_what_runs(running);
        self.say_the_ground_of_the_card(place.page, window, cx);
        self.place_the_card(Request::PlaceRunning(place));
    }

    fn say_what_runs(
        &mut self,
        running: Rc<Running>,
    ) {
        let said = self.over.running.as_ref();
        if said.is_some_and(|said| Rc::ptr_eq(said, &running)) {
            return;
        }
        if said != Some(&running) {
            self.ports
                .voice
                .say(&Request::Running(Box::new((*running).clone())));
        }
        self.over.running = Some(running);
    }

    fn place_the_card(
        &mut self,
        place: Request,
    ) {
        if self.over.card.as_ref() == Some(&place) {
            return;
        }
        self.ports.voice.say(&place);
        self.over.card = Some(place);
    }

    fn place_of_the_card(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<RunningPlace> {
        if self.is_covered(cx) {
            return None;
        }
        let stage = self.stage.read(cx);
        let column = stage.column(Page::Threads, window, cx)?;
        let scene = stage.scene(window, cx);
        let list = scene.visible().find(|place| place.page == Page::Threads)?;
        let page = Frame {
            x: column.room.x,
            width: column.room.width,
            ..column.seen
        };
        Some(RunningPlace {
            page,
            round: column.round,
            clip: column.seen,
            opacity: self.threads.read(cx).share_of_the_lists() * (1.0 - list.shade),
            come: stage.come(),
            veil: color(
                Theme::of(window, cx)
                    .palette(Surface::Ground)
                    .pane_chrome_bg(),
            ),
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::HeldRow;
    use sidebar::{Command, DemoShell, ProjectId};
    use ui::Vibrancy;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open, open_with};

    const PHONE: gpui::Pixels = px(402.0);

    #[gpui::test]
    fn the_card_has_the_veil_of_the_page_it_lies_on(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let veiled = |cx: &mut App| Theme::app(cx).with_vibrancy(Vibrancy::Veiled).install(cx);
        opened.window.update(|_, cx| veiled(cx));
        opened.paint("inv");
        opened.settle();
        let place = opened.card().expect("a card");
        assert!(place.veil.alpha < 1.0, "{place:?}");
    }

    #[gpui::test]
    fn the_card_moves_with_the_list_and_is_cut_where_a_thread_lies(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let rests = opened.card().expect("a card");
        assert_eq!((rests.page.x, rests.page.width), (0.0, 402.0));
        assert_eq!((rests.page, rests.opacity), (rests.clip, 1.0));
        opened.open_the_hosts();
        let beside = opened.card().expect("a card");
        assert_eq!((beside.page.x, beside.page.width), (88.0, 402.0));
        assert_eq!((rests.round.0, beside.round), (0.0, (52.0, 0.0)));
        opened.press("shut-strip");
        opened.hear_outcome("chat");
        opened.wait(std::time::Duration::from_millis(100));
        let under = opened.card().expect("a card");
        assert!(under.clip.width < 402.0 && under.clip.width > 0.0);
        opened.settle();
        assert_eq!(opened.card(), None);
    }

    #[gpui::test]
    fn the_card_is_placed_again_where_it_stood_after_every_way_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let rests = opened.card().expect("a card");
        for round in ["opened", "opened again"] {
            opened.hear_outcome("chat");
            opened.settle();
            assert_eq!(opened.card(), None, "{round}");
            opened.press("back-thread");
            opened.settle();
            assert_eq!(opened.card(), Some(rests), "{round}");
        }
        assert_eq!(
            opened.times_running_was_said(),
            1,
            "only the place is said again"
        );
    }

    #[gpui::test]
    fn what_runs_is_said_once_and_again_when_it_changed(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let said = opened.times_running_was_said();
        assert_eq!(said, 1);
        opened.open_the_hosts();
        opened.press("shut-strip");
        opened.settle();
        assert_eq!(opened.times_running_was_said(), said);
        opened.tell(r#"{"kind":"seekRunning","text":"no such thread"}"#);
        opened.settle();
        assert_eq!(opened.times_running_was_said(), said + 1);
    }

    #[gpui::test]
    fn the_card_is_handed_the_ground_of_the_page_and_again_when_it_changes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let grounds = |opened: &Opened| {
            opened.spoken.all(|said| match said {
                Request::RunningGround(ground) => Some(ground.clone()),
                _ => None,
            })
        };
        let plain = grounds(&opened);
        assert_eq!(plain.len(), 1);
        opened.change();
        opened.settle();
        assert_eq!(
            grounds(&opened).len(),
            1,
            "the same ground is not sent again"
        );
        opened.paint("inv");
        opened.settle();
        let painted = grounds(&opened);
        assert_eq!(painted.len(), 2);
        assert_ne!(painted.last(), plain.last());
        let place = opened.card().expect("a card");
        assert!(place.come <= 0.0 && place.veil.alpha > 0.0, "{place:?}");
    }

    #[gpui::test]
    fn without_a_space_there_is_no_card_and_offline_it_still_starts_a_thread(
        cx: &mut TestAppContext
    ) {
        let opened = open_with(cx, (Route::default(), PHONE), DemoShell::on_empty_host());
        assert_eq!(opened.card(), None);
        let mut opened = open_with(cx, (Route::default(), PHONE), DemoShell::on_down_host());
        assert!(opened.card().is_some());
        opened.tell(r#"{"kind":"newThread"}"#);
        opened.settle();
        assert!(opened.asked(&Command::NewThread(ProjectId::from("inv"))));
    }

    #[gpui::test]
    fn the_card_fades_out_while_the_search_is_pulled_down(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        assert!(opened.swipe((0.0, 300.0)));
        opened.settle();
        let card = opened.card().expect("a card");
        assert!(card.opacity <= 0.0, "{card:?}");
    }

    fn held(
        opened: &Opened,
        row: &str,
    ) -> Option<HeldRow> {
        let asked = format!(
            r#"{{"kind":"holdRunning","row":"{row}","frame":{{"x":18,"y":620,"width":366,"height":50}}}}"#
        );
        match opened.ear.asked(&asked) {
            Some(Request::Row { row }) => row,
            other => panic!("an answer: {other:?}"),
        }
    }

    #[gpui::test]
    fn a_held_row_has_its_menu_and_a_tap_opens_its_thread(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        let row = held(&opened, "row inv chat").expect("its menu");
        assert_eq!((row.frame.y, row.movable), (620.0, false));
        assert_eq!(held(&opened, "row inv gone"), None);
        opened.tell(r#"{"kind":"openRunning","row":"row inv chat"}"#);
        opened.settle();
        assert_eq!(opened.standing().0, Page::Thread);
        assert_eq!(opened.read(), Some("chat".to_owned()));
    }

    #[gpui::test]
    fn no_page_slides_behind_a_card_that_is_up(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), PHONE));
        for (raised, slides) in [(true, false), (false, true)] {
            opened.tell(&format!(
                r#"{{"kind":"runningStands","height":248,"raised":{raised}}}"#
            ));
            assert_eq!(opened.swipe((-40.0, 0.0)), slides, "{raised}");
        }
    }
}
