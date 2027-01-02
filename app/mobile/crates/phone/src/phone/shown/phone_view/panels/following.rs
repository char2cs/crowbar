use gpui::{Context, Window};
use gradient::SpaceTheme;
use sidebar::ProjectId;
use stageview::RailButton;
use store::StoredTheme;
use threadview::Source;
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
        let buttons = [RailButton::Theme, RailButton::Settings, RailButton::AddHost];
        self.stage
            .update(cx, |stage, cx| stage.offer(buttons.into(), cx));
    }

    pub(crate) fn worn_theme(&self) -> SpaceTheme {
        self.shown_theme_of(self.ports.places.active_project().as_ref())
    }

    pub(crate) fn blend_the_spaces(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let blend = self.threads.read(cx).space_blend();
        let blend =
            blend.map(|(ends, come)| (ends.map(|space| self.shown_theme_of(Some(&space))), come));
        self.stage
            .update(cx, |stage, cx| stage.blend(blend, window, cx));
    }

    fn shown_theme_of(
        &self,
        space: Option<&ProjectId>,
    ) -> SpaceTheme {
        let Some(space) = space else {
            return SpaceTheme::default();
        };
        let tried = self.panels.theme.worn(space.as_str());
        tried
            .cloned()
            .unwrap_or_else(|| theme_of(&*self.ports.places, space))
    }
}

pub(crate) fn theme_of(
    places: &dyn Source,
    space: &ProjectId,
) -> SpaceTheme {
    StoredTheme::new(space.clone(), places.space_theme(space)).read()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::LookChoice;
    use sheet::Scheme;

    use crate::phone::shown::phone_view::panels::test_support::{
        SETTINGS_KEY, at_home, sheet, theme,
    };
    use crate::phone::shown::test_support::opened::Opened;

    #[gpui::test]
    fn an_open_sheet_shows_what_was_changed_elsewhere(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.tell(SETTINGS_KEY);
        opened.tell(r#"{"kind":"press","id":"root:appearance/open"}"#);
        let before = sheet(&opened);
        opened.set("uiFontSize", 20.0);
        opened.change();
        assert_ne!(sheet(&opened), before);
    }

    #[gpui::test]
    fn light_and_dark_are_chosen_with_any_space_and_with_none(cx: &mut TestAppContext) {
        type Ready = fn(&mut Opened);
        const CASES: [(Ready, &str, bool); 3] = [
            (|_| {}, "inv", true),
            (
                |opened| {
                    opened.desk.name.set(Some(""));
                    opened.change();
                },
                "Theme",
                true,
            ),
            (|opened| opened.show_host("elsewhere"), "Theme", false),
        ];
        for (make_ready, title, has_colors) in CASES {
            let mut opened = at_home(cx);
            make_ready(&mut opened);
            opened.open_the_hosts();
            opened.press_part("rail-theme");
            opened.tell(r#"{"kind":"pickScheme","scheme":"dark"}"#);
            let theme = theme(&opened).expect(title);
            assert_eq!((theme.title.as_str(), theme.scheme), (title, Scheme::Dark));
            assert_eq!(theme.colors.is_some(), has_colors, "{title}");
            let kept = opened.setting(LookChoice::MODE);
            assert_eq!(kept.as_deref(), Some("dark"), "{title}");
        }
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
