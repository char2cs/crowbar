use gpui::{Context, Window};
use settings::PageId;
use sheet::Answer;
use sidebar::HostId;

use crate::phone::panel::settings::settings_event::SettingsEvent;
use crate::phone::panel::theme::theme_event::ThemeEvent;
use crate::phone::shown::phone_view::PhoneView;

const OF_AN_EXTENSION: &str = "settings.extensions.";

impl PhoneView {
    pub(crate) fn tell_the_panels(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.answer_the_approval(answer);
        let settings = self.panels.settings.hear(answer);
        let theme = self.panels.theme.hear(answer);
        if theme == Some(ThemeEvent::Worn) {
            let theme = self.worn_theme();
            self.stage
                .update(cx, |stage, cx| stage.wear(theme, window, cx));
        }
        self.wear_the_chosen_look(window, cx);
        if let Some(event) = settings {
            self.leave_the_settings(event, window, cx);
        }
    }

    pub(crate) fn is_for_a_panel(
        &self,
        answer: &Answer,
    ) -> bool {
        let is_pressed = matches!(
            answer,
            Answer::Press { .. }
                | Answer::PickEntry { .. }
                | Answer::Set { .. }
                | Answer::MoveRow { .. }
                | Answer::LeavePage { .. }
        );
        is_pressed && self.panels.settings.is_open()
    }

    pub(crate) fn open_settings_of(
        &mut self,
        command: &str,
    ) -> bool {
        let Some(extension) = command.strip_prefix(OF_AN_EXTENSION) else {
            return false;
        };
        self.open_settings(Some(PageId::of_extension(extension)));
        true
    }

    fn leave_the_settings(
        &mut self,
        event: SettingsEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            SettingsEvent::AddHost => Self::add_host(window, cx),
            SettingsEvent::Host(host) => self.pick_host(&HostId::from(host.as_str()), window, cx),
            SettingsEvent::Theme => self.open_the_shown_theme(window, cx),
            SettingsEvent::ExtensionPage {
                extension,
                name,
                entry,
            } => self.open_extension_page((&extension, &name, &entry), window, cx),
            SettingsEvent::Closed => self.follow(window, cx),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::Theme;

    use crate::phone::shown::phone_view::panels::test_support::{
        SETTINGS_KEY, at_home, pages, theme_title,
    };
    use crate::phone::shown::test_support::opened::Opened;

    const ANOTHER_THEME: &str = r#"{"kind":"pickSwatch","swatch":2}"#;
    const CLOSED: &str = r#"{"kind":"closed","id":"theme"}"#;

    fn worn(opened: &mut Opened) -> Theme {
        opened.window.update(|window, cx| Theme::of(window, cx))
    }

    #[gpui::test]
    fn the_page_behind_wears_the_theme_that_is_tried(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        let before = worn(&mut opened);
        opened.tell(ANOTHER_THEME);
        assert_ne!(worn(&mut opened), before);
        opened.tell(CLOSED);
    }

    #[gpui::test]
    fn the_theme_of_a_space_left_behind_colours_no_other(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        opened.show_host("elsewhere");
        let ground = opened.ground();
        assert!(ground.is_some());
        opened.tell(ANOTHER_THEME);
        assert_eq!(opened.ground(), ground);
    }

    #[gpui::test]
    fn what_the_settings_lead_to_opens_in_their_place(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        for (row, opens_the_theme) in [("root:theme/open", true), ("root:extensions/open", false)] {
            opened.tell(SETTINGS_KEY);
            opened.tell(&format!(r#"{{"kind":"press","id":"{row}"}}"#));
            assert_eq!(theme_title(&opened).is_some(), opens_the_theme, "{row}");
        }
        assert_eq!(pages(&opened).len(), 2);
    }

    #[gpui::test]
    fn the_chat_opens_the_settings_of_an_extension(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.hear_outcome("chat");
        opened.settle();
        opened.load();
        opened.page_says(r#"{"sdk":1,"kind":"command.run","command":"settings.extensions.notes"}"#);
        assert_eq!(
            pages(&opened).last().map(String::as_str),
            Some("extension-notes")
        );
    }

    #[gpui::test]
    fn what_ios_draws_wears_the_space_that_is_shown(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        let plain = opened.accent();
        assert!(plain.is_some());
        assert!(opened.swipe((-300.0, 0.0)));
        opened.change();
        let website = opened.accent();
        assert_ne!(website, plain, "another space");
        assert!(opened.swipe((300.0, 0.0)));
        opened.change();
        assert_eq!(opened.accent(), plain, "and back");
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        opened.tell(ANOTHER_THEME);
        let tried = opened.accent();
        assert_ne!(tried, plain, "while it is chosen");
        opened.tell(r#"{"kind":"pickSwatch","swatch":4}"#);
        assert_ne!(opened.accent(), tried, "and the next one at once");
    }

    #[gpui::test]
    fn what_ios_draws_follows_a_theme_from_the_desktop(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        let plain = opened.accent();
        let said = opened.looks();
        opened.settle();
        assert_eq!(opened.looks(), said, "nothing has changed");
        opened.paint("inv");
        assert_ne!(opened.accent(), plain);
        assert_eq!(opened.looks(), said + 1);
    }
    #[gpui::test]
    fn a_theme_chosen_here_reaches_the_computer_and_the_desktop_s_answer_comes_back(
        cx: &mut TestAppContext
    ) {
        let mut opened = at_home(cx);
        let plain = opened.accent();
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        opened.tell(ANOTHER_THEME);
        let chosen = opened.accent();
        assert!(opened.desk.themes.borrow().contains_key("inv"), "sent");
        opened.paint("inv");
        let from_the_desktop = opened.accent();
        assert!(
            ![plain, chosen].contains(&from_the_desktop),
            "the open sheet follows"
        );
        opened.tell(CLOSED);
        assert_eq!(opened.accent(), from_the_desktop, "and keeps it");
    }

    #[gpui::test]
    fn a_theme_the_computer_refuses_goes_back_with_a_message(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        let plain = opened.accent();
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        opened.tell(ANOTHER_THEME);
        assert_ne!(opened.accent(), plain, "shown at once");
        opened.desk.themes.borrow_mut().remove("inv");
        opened.send(store::Outcome::Refused {
            title: "Failed to change theme".into(),
            reason: "the computer cannot be reached".into(),
        });
        opened.change();
        assert_eq!(opened.accent(), plain);
        let title = opened.problem().map(|(title, _)| title);
        assert_eq!(title.as_deref(), Some("Failed to change theme"));
    }
}
