use gpui::Context;
use gradient::SpaceTheme;
use sidebar::ProjectId;
use stageview::RailButton;
use ui::Theme;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn feed_the_panels(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.ports.hosts.deliver_settings();
        self.panels.settings.follow();
        let backing = backdrop::conditions_of(&Theme::app(cx)).backing();
        self.panels.theme.follow(backing);
        let theme = self.ports.places.active_project();
        let theme = theme.map(|_| RailButton::Theme);
        let always = [RailButton::Settings, RailButton::AddHost];
        let buttons = theme.into_iter().chain(always).collect();
        self.stage.update(cx, |stage, cx| stage.offer(buttons, cx));
    }

    pub(crate) fn worn_theme(&self) -> SpaceTheme {
        let space = self.ports.places.active_project();
        let space = space.as_ref().map(ProjectId::as_str);
        let tried = space.and_then(|space| self.panels.theme.worn(space));
        tried
            .cloned()
            .unwrap_or_else(|| self.ports.hosts.theme(space))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::LookChoice;

    use crate::phone::shown::phone_view::panels::test_support::{SETTINGS_KEY, at_home, sheet};

    #[gpui::test]
    fn an_open_sheet_shows_what_was_changed_elsewhere(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.tell(SETTINGS_KEY);
        let before = sheet(&opened);
        opened.set(LookChoice::MODE, "dark");
        opened.change();
        assert_ne!(sheet(&opened), before);
    }

    #[gpui::test]
    fn without_a_space_there_is_no_theme_to_change(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.show_host("elsewhere");
        opened.open_the_hosts();
        assert!(opened.find_part("rail-theme").is_none());
        assert!(opened.find_part("rail-settings").is_some());
    }
}
