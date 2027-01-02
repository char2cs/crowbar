use gpui::App;
use sheet::Request;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::screen::Screen;

impl PhoneView {
    pub(crate) fn tell_a_new_screen(
        &mut self,
        cx: &App,
    ) {
        let screen = Some(self.screen(cx));
        if self.screen == screen {
            return;
        }
        self.screen = screen;
        self.ports.voice.say(&Request::ScreenChanged);
    }

    fn screen(
        &self,
        cx: &App,
    ) -> Screen {
        if let Some(arrival) = self.shown_arrival(cx) {
            return Screen::Arrival(arrival.step(cx));
        }
        if self.dialog.is_some() {
            return Screen::Dialog;
        }
        Screen::Page {
            host: self.route.host().map(str::to_owned),
            page: self.route.page(),
            level: self.route.level(),
            thread: self.route.thread_id().map(str::to_owned),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sheet::Request;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    fn told(opened: &Opened) -> usize {
        opened
            .spoken
            .times(|said| matches!(said, Request::ScreenChanged))
    }

    fn rest(opened: &mut Opened) {
        opened.wait(Duration::from_secs(5));
        opened.frame();
    }

    #[gpui::test]
    fn each_new_screen_is_told_once_it_rests(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        rest(&mut opened);
        assert_eq!(told(&opened), 1, "the first one");
        opened.change();
        rest(&mut opened);
        assert_eq!(told(&opened), 1, "nothing else is shown");
        opened.hear_outcome("chat");
        assert_eq!(told(&opened), 1, "it still slides");
        opened.load();
        rest(&mut opened);
        assert_eq!(told(&opened), 2, "a thread");
        opened.press("back-thread");
        rest(&mut opened);
        assert_eq!(told(&opened), 3, "back");
    }
}
