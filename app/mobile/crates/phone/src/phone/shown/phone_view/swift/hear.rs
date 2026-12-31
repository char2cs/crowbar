use gpui::{Context, Pixels, Window, px};
use sheet::{Answer, KeyboardHolder};
use webview::KeyboardMotion;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::around::around;
use crate::phone::swift::heard::key_command::KeyCommand;
use crate::phone::swift::heard::surroundings::Surroundings;

impl PhoneView {
    pub fn hear(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let is_kept = self.is_kept_from_the_pages(answer);
        self.tell_the_arrival(answer, window, cx);
        self.tell_the_panels(answer, window, cx);
        if is_kept {
            return;
        }
        if let Some(wish) = self.wish_of(answer) {
            return self.answer_wish(&wish, answer, cx);
        }
        match answer {
            Answer::OpenLink { link } => self.follow_link(link, window, cx),
            Answer::Slide { .. } => self.slide(answer, window, cx),
            Answer::Keyboard { .. } => {
                self.make_room(answer, cx);
                self.tell_threads(answer, cx);
            },
            Answer::Surroundings { .. } => self.follow_the_device(answer, window, cx),
            Answer::NewThread => self.tell_threads(answer, cx),
            Answer::PickEntry { .. }
            | Answer::PressButton { .. }
            | Answer::PickPlace { .. }
            | Answer::Closed { .. }
            | Answer::Carry { .. } => {
                self.tell_threads(answer, cx);
                self.tell_the_code(answer, window, cx);
            },
            Answer::MenuClosed { .. }
            | Answer::Press { .. }
            | Answer::AddFiles { .. }
            | Answer::RemoveFile { .. }
            | Answer::Attach => self.tell_the_code(answer, window, cx),
            Answer::Shortcut { id } => self.press_key(id, cx),
            Answer::Leave => self.keep_the_tabs(cx),
            Answer::Return => self.ports.hosts.come_back(),
            other => tracing::debug!(?other, "no page of this app answers this yet"),
        }
    }

    fn is_kept_from_the_pages(
        &self,
        answer: &Answer,
    ) -> bool {
        let is_for_a_page = matches!(answer, Answer::NewThread | Answer::Shortcut { .. });
        let is_covered = is_for_a_page && self.is_covered();
        is_covered || self.is_for_a_panel(answer)
    }

    fn tell_threads(
        &self,
        answer: &Answer,
        cx: &mut Context<'_, Self>,
    ) {
        self.threads
            .update(cx, |threads, cx| threads.answer(answer, cx));
    }

    fn follow_the_device(
        &mut self,
        told: &Answer,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(surroundings) = Surroundings::of(told) {
            self.stand_in(surroundings, window, cx);
        }
        if let Some(around) = around(told) {
            self.surround_the_pages(around, cx);
        }
    }

    fn make_room(
        &self,
        told: &Answer,
        cx: &mut Context<'_, Self>,
    ) {
        let Answer::Keyboard {
            height,
            duration,
            curve,
            holder,
        } = told
        else {
            return;
        };
        let motion = KeyboardMotion {
            seconds: f64::from(*duration),
            curve: *curve,
        };
        let room = room_for(*holder, px(*height));
        self.stage
            .update(cx, |stage, cx| stage.make_room(room, motion, cx));
    }

    fn press_key(
        &mut self,
        id: &str,
        cx: &mut Context<'_, Self>,
    ) {
        match KeyCommand::of_id(id) {
            Some(KeyCommand::NewThread) => self.tell_threads(&Answer::NewThread, cx),
            Some(KeyCommand::CloseTab) => self.close_the_tab(cx),
            Some(KeyCommand::Settings) => self.open_settings(None),
            None => tracing::warn!(id, "Swift pressed a key nobody offered"),
        }
    }
}

fn room_for(
    holder: KeyboardHolder,
    height: Pixels,
) -> Pixels {
    match holder {
        KeyboardHolder::Gpui | KeyboardHolder::Web => height,
        KeyboardHolder::Sheet | KeyboardHolder::Nobody => Pixels::ZERO,
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::TestAppContext;
    use stage::Page;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const SWIPE_BACK: &str = r#"{"kind":"findSwipe","at":{"x":120,"y":400},"movement":{"x":12,"y":0},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;

    fn slide(
        opened: &mut Opened,
        (travelled, speed): (f32, f32),
        phase: &str,
    ) {
        opened.tell(&format!(
            r#"{{"kind":"slide","at":{{"x":120,"y":400}},"travelled":{{"x":{travelled},"y":0}},"speed":{{"x":{speed},"y":0}},"phase":"{phase}"}}"#
        ));
    }

    #[gpui::test]
    fn a_finger_leads_the_page_and_lets_go(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        for (phase, speed, page) in [
            ("ended", 900.0, Page::Threads),
            ("cancelled", 900.0, Page::Thread),
        ] {
            let mut opened = open(cx, (route.clone(), px(402.0)));
            slide(&mut opened, (60.0, 0.0), "began");
            assert_eq!(opened.left_of("page-thread"), px(0.0), "nobody asked");
            let begins = Some(sheet::Request::Swipe { begins: true });
            assert_eq!(opened.ear.asked(SWIPE_BACK), begins);
            slide(&mut opened, (12.0, 0.0), "began");
            slide(&mut opened, (60.0, 0.0), "moved");
            assert_eq!(opened.left_of("page-thread"), px(60.0));
            slide(&mut opened, (60.0, speed), phase);
            opened.wait(Duration::from_secs(5));
            assert_eq!(opened.standing().0, page, "{phase}");
        }
    }

    #[gpui::test]
    fn the_app_that_comes_back_wakes_its_hosts(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(r#"{"kind":"leave"}"#);
        assert_eq!(opened.woken(), 0);
        opened.tell(r#"{"kind":"return"}"#);
        assert_eq!(opened.woken(), 1);
    }

    #[test]
    fn only_a_page_of_ours_makes_room() {
        for (holder, room) in [
            (KeyboardHolder::Gpui, 300.0),
            (KeyboardHolder::Web, 300.0),
            (KeyboardHolder::Sheet, 0.0),
            (KeyboardHolder::Nobody, 0.0),
        ] {
            assert_eq!(room_for(holder, px(300.0)), px(room), "{holder:?}");
        }
    }
}
