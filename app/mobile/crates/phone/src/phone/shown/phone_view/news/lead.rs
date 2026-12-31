use gpui::{Context, Window};
use stageview::{RailButton, StageEvent};

use crate::phone::route::Route;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn hear_stage(
        &mut self,
        event: &StageEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            StageEvent::Moved => {
                self.keep_the_place(cx);
                self.give_the_keyboard_to_the_shown_page(window, cx);
            },
            StageEvent::Host(host) => self.pick_host(host, window, cx),
            StageEvent::Rail(RailButton::AddHost) => Self::add_host(window, cx),
            StageEvent::Title(page) => self.press_the_title(*page, cx),
            StageEvent::Button(_, button) => self.press_in_the_header(button, window, cx),
            StageEvent::Rail(RailButton::Theme) => self.open_the_shown_theme(window, cx),
            StageEvent::Rail(RailButton::Settings) => self.open_settings(None),
        }
    }

    pub(crate) fn go(
        &mut self,
        change: impl FnOnce(&mut Route),
    ) {
        let before = self.route.clone();
        change(&mut self.route);
        if before == self.route {
            return;
        }
        self.route.save(&*self.ports.keeper);
        if before.read_thread() != self.route.read_thread() {
            self.ports.hosts.read(self.route.read_thread());
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::{Command, ProjectId, RowId};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn a_new_thread_starts_where_the_list_stands(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(r#"{"kind":"newThread"}"#);
        assert!(opened.asked(&Command::NewThread(ProjectId::from("inv"))));
        opened.press_part("row inv demo");
        opened.tell(r#"{"kind":"newThread"}"#);
        assert!(opened.asked(&Command::Thread(RowId::from("demo"))));
    }
}
