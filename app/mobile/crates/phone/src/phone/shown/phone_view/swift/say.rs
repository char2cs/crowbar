use gpui::{App, Context, Window};
use sheet::Request;
use ui::Theme;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::key_command::KeyCommand;
use crate::phone::swift::said::look::look;
use crate::phone::swift::said::new_thread::new_thread;

impl PhoneView {
    pub(crate) fn say_new_thread(
        &mut self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let button = self.new_thread_button(window, cx);
        if self.button.as_ref() == Some(&button) {
            return;
        }
        self.ports.voice.say(&button);
        self.button = Some(button);
    }

    pub(crate) fn say_shortcuts(
        &mut self,
        cx: &App,
    ) {
        let keymap = self.ports.hosts.keymap();
        let new_thread = self.ports.places.active_project();
        let new_thread = new_thread.filter(|_| !self.is_covered());
        let new_thread = new_thread.map(|_| KeyCommand::NewThread);
        let close_tab = self.tab_to_close(cx).filter(|_| !self.is_covered());
        let close_tab = close_tab.map(|_| KeyCommand::CloseTab);
        let everywhere = [KeyCommand::Settings, KeyCommand::Search];
        let everywhere = everywhere.into_iter().filter(|_| !self.is_covered());
        let commands = new_thread.into_iter().chain(close_tab).chain(everywhere);
        let items = commands
            .filter_map(|command| command.shortcut(&keymap))
            .collect();
        let shortcuts = Request::Shortcuts { items };
        if self.shortcuts.as_ref() == Some(&shortcuts) {
            return;
        }
        self.ports.voice.say(&shortcuts);
        self.shortcuts = Some(shortcuts);
    }

    pub(crate) fn say_the_ground(
        &mut self,
        cx: &App,
    ) {
        let arrival = self.arrival.as_ref();
        let ground =
            arrival.map_or_else(|| Theme::app(cx).appearance(), |arrival| arrival.ground(cx));
        if self.ground == Some(ground) {
            return;
        }
        self.ports.voice.put_the_bar_on(ground);
        self.ground = Some(ground);
    }

    pub(crate) fn say_look(
        &self,
        cx: &App,
    ) {
        self.ports.voice.say(&look(&Theme::app(cx)));
    }

    fn new_thread_button(
        &self,
        window: &Window,
        cx: &App,
    ) -> Request {
        let is_open = !self.is_covered();
        let is_known =
            is_open && self.chosen_host().is_some() && self.ports.places.active_project().is_some();
        if !is_known {
            return Request::HideNewThread;
        }
        let height = window.viewport_size().height.into();
        let below = window.insets().safe_area.bottom.into();
        new_thread(&self.stage.read(cx).scene(window, cx), (height, below))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{open, open_with};

    #[gpui::test]
    fn the_new_thread_button_follows_the_list(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!(opened.button_at(), Some(328.0));
        opened.open_the_hosts();
        assert_eq!(opened.button_at(), Some(416.0), "it moves with its page");
        opened.press("shut-strip");
        opened.hear_outcome("chat");
        opened.wait(Duration::from_secs(5));
        assert_eq!(opened.button_at(), None);
    }

    #[gpui::test]
    fn without_a_space_there_is_nothing_to_start(cx: &mut TestAppContext) {
        let opened = open_with(
            cx,
            (Route::default(), px(402.0)),
            DemoShell::on_empty_host(),
        );
        assert_eq!(opened.button_at(), None);
        assert_eq!(opened.shortcuts(), ["settings", "search"]);
    }

    #[gpui::test]
    fn a_key_is_offered_while_it_has_something_to_do(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        assert_eq!(opened.shortcuts(), ["new-thread", "settings", "search"]);
        opened.at_the_desk(|desk, cx| desk.open_file("main.rs", cx));
        assert_eq!(
            opened.shortcuts(),
            ["new-thread", "close-tab", "settings", "search"]
        );
        assert_eq!(opened.keys(), ["n", "w", ",", "k"]);
        opened.choose(Some("mod+shift+y"), None);
        assert_eq!(opened.keys(), ["y", "w", ",", "k"]);
        opened.tell(r#"{"kind":"shortcut","id":"close-tab"}"#);
        opened.settle();
        assert_eq!(opened.tabs(), 0);
        assert_eq!(opened.shortcuts(), ["new-thread", "settings", "search"]);
    }
}
