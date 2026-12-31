use gpui::{Context, Window};
use stageview::{RailButton, StageEvent};

use crate::phone::route::Route;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(super) fn hear_stage(
        &mut self,
        event: &StageEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            StageEvent::Moved => self.keep_the_place(cx),
            StageEvent::Host(host) => self.pick_host(host, window, cx),
            StageEvent::Rail(RailButton::AddHost) => Self::add_host(window, cx),
            StageEvent::Title(_) | StageEvent::Button(..) | StageEvent::Rail(_) => {
                tracing::debug!(?event, "the page that answers this is not open");
            },
        }
    }

    pub(super) fn close_tab(&mut self) {
        self.go(Route::close_tab);
    }

    pub(super) fn go(
        &mut self,
        change: impl FnOnce(&mut Route),
    ) {
        let before = self.route.clone();
        change(&mut self.route);
        if before == self.route {
            return;
        }
        self.route.save(&*self.ports.keeper);
        self.say_shortcuts();
        if before.thread_id() != self.route.thread_id() {
            self.ports.hosts.read(self.route.thread_id());
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::{Command, ProjectId, RowId};

    use super::*;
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
