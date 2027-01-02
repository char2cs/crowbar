use gpui::{Context, Window};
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
        self.theme_of(self.ports.places.active_project().as_ref())
    }

    pub(crate) fn blend_the_spaces(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let blend = self.threads.read(cx).space_blend();
        let blend = blend.map(|(ends, come)| (ends.map(|space| self.theme_of(Some(&space))), come));
        self.stage
            .update(cx, |stage, cx| stage.blend(blend, window, cx));
    }

    fn theme_of(
        &self,
        space: Option<&ProjectId>,
    ) -> SpaceTheme {
        let space = space.map(ProjectId::as_str);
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

    #[gpui::test]
    fn the_grounds_of_two_spaces_mix_while_a_finger_is_between_them(cx: &mut TestAppContext) {
        const AT: &str = r#"{"kind":"slide","at":{"x":200,"y":300},"travelled":{"x":-150,"y":0},"speed":{"x":0,"y":0},"phase":"#;
        const ASKS: &str = r#"{"kind":"findSwipe","at":{"x":200,"y":300},"movement":{"x":-12,"y":0},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;
        let mut opened = at_home(cx);
        let ground = opened.page_ground();
        assert!(ground.is_some());
        assert!(opened.ear.asked(ASKS).is_some());
        opened.tell(&format!(r#"{AT}"began"}}"#));
        opened.tell(&format!(r#"{AT}"moved"}}"#));
        assert_ne!(opened.page_ground(), ground);
        opened.tell(&format!(r#"{AT}"cancelled"}}"#));
        opened.settle();
        assert_eq!(opened.page_ground(), ground);
    }
}
