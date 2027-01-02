use gpui::{App, Context, Window};
use sheet::Answer;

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
        let is_kept = self.is_kept_from_the_pages(answer, cx);
        self.tell_what_covers(answer, window, cx);
        if is_kept {
            return;
        }
        if let Some(wish) = self.wish_of(answer) {
            return self.answer_wish(&wish, answer, cx);
        }
        self.hear_on_the_pages(answer, window, cx);
    }

    fn hear_on_the_pages(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match answer {
            Answer::Slide { .. } => self.slide(answer, window, cx),
            Answer::Keyboard { .. } => self.follow_the_keyboard(answer, window, cx),
            Answer::KeyboardPutAway => self.take_the_keyboard_from_the_pages(cx),
            Answer::Surroundings { .. } => self.follow_the_device(answer, window, cx),
            Answer::NewThread
            | Answer::OpenRunning { .. }
            | Answer::SeekRunning { .. }
            | Answer::RunningStands { .. }
            | Answer::Picture { .. } => self.tell_threads(answer, cx),
            Answer::ScrollToTop => self.scroll_to_the_top(window, cx),
            Answer::Escape => self.stage.update(cx, |stage, cx| stage.escape(window, cx)),
            Answer::DismissNote { id } => self.dismiss_note(id, cx),
            Answer::PressHeaderButton { id } => self.press_in_a_header(id, window, cx),
            Answer::PickEntry { .. }
            | Answer::PressButton { .. }
            | Answer::PickPlace { .. }
            | Answer::Closed { .. }
            | Answer::Landed => self.tell_both(answer, window, cx),
            Answer::Carry { row, at, phase } => drop(self.carry(row, (*at, *phase), cx)),
            Answer::MenuClosed { .. }
            | Answer::Press { .. }
            | Answer::AddFiles { .. }
            | Answer::RemoveFile { .. }
            | Answer::Attach => self.tell_the_code(answer, window, cx),
            Answer::Shortcut { id } => self.press_key(id, window, cx),
            Answer::CameraRefused => self.tell_the_camera_is_off(),
            Answer::Leave => self.go_away(cx),
            Answer::Return => self.come_back(answer, window, cx),
            other => tracing::debug!(?other, "no page of this app answers this yet"),
        }
    }

    fn follow_the_keyboard(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.make_room(answer, window, cx);
        self.tell_threads(answer, cx);
    }

    fn go_away(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.work.desk.read(cx).keep_unsaved(cx);
        self.ports.hosts.leave();
    }

    fn come_back(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.ports.hosts.come_back();
        self.tell_the_code(answer, window, cx);
    }

    fn tell_what_covers(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell_the_arrival(answer, window, cx);
        self.tell_the_panels(answer, window, cx);
        self.answer_the_camera(answer);
    }

    fn is_kept_from_the_pages(
        &self,
        answer: &Answer,
        cx: &App,
    ) -> bool {
        let is_for_a_page = matches!(
            answer,
            Answer::NewThread
                | Answer::OpenRunning { .. }
                | Answer::Shortcut { .. }
                | Answer::ScrollToTop
        );
        let is_covered = is_for_a_page && self.is_covered(cx);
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

    fn tell_both(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell_threads(answer, cx);
        self.tell_the_code(answer, window, cx);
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

    fn press_in_a_header(
        &self,
        id: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.stage
            .update(cx, |stage, cx| stage.press(id, window, cx));
    }

    fn press_key(
        &mut self,
        id: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match KeyCommand::of_id(id) {
            Some(KeyCommand::NewThread) => self.tell_threads(&Answer::NewThread, cx),
            Some(KeyCommand::CloseTab) => self.close_the_tab(cx),
            Some(KeyCommand::Settings) => self.open_settings(None),
            Some(KeyCommand::Search) => self.search(window, cx),
            None => {
                let id = id.to_owned();
                self.tell_the_code(&Answer::Shortcut { id }, window, cx);
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::Command;
    use stage::Page;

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
    fn the_hosts_hear_that_the_app_leaves_and_comes_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(r#"{"kind":"leave"}"#);
        assert_eq!(opened.left_and_woken(), (1, 0));
        opened.tell(r#"{"kind":"return"}"#);
        assert_eq!(opened.left_and_woken(), (1, 1));
    }

    #[gpui::test]
    fn a_picked_picture_reaches_the_space_that_asked_for_it(cx: &mut TestAppContext) {
        const PICTURE: &str = r#"{"kind":"picture","id":"picture","file":{"name":"a.png","path":"/tmp/a.png","mime":"image/png","bytes":3}}"#;
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.pick("space website", "Change icon…");
        opened.press_alert("Choose a picture…", None);
        opened.tell(PICTURE);
        let sets_it = |command: &Command| matches!(command, Command::SetSpaceIcon { .. });
        assert!(opened.asked_any(sets_it));
    }
}
