use gpui::{Context, Subscription, Window};
use ui::{Appearance, Theme};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::surroundings::Surroundings;

impl PhoneView {
    pub(crate) fn follow_the_system(
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Subscription {
        cx.observe_window_appearance(window, |view, window, cx| {
            let system = Appearance::from(window.appearance());
            view.dress(Theme::app(cx).with_system(system), window, cx);
        })
    }

    pub(crate) fn wear_the_chosen_look(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.look.take(self.ports.hosts.look()) {
            self.dress(Theme::app(cx), window, cx);
        }
    }

    pub(crate) fn stand_in(
        &mut self,
        surroundings: Surroundings,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        cx.set_global(surroundings.motion);
        let theme = Theme::app(cx).with_system(surroundings.system);
        self.dress(theme.with_text_scale(surroundings.text_scale), window, cx);
    }

    fn dress(
        &mut self,
        theme: Theme,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.look.dress(theme).install(cx);
        self.stage
            .update(cx, |stage, cx| stage.follow_look(window, cx));
        self.say_look(cx);
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Scheme;
    use stage::Page;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    fn surroundings(
        look: &str,
        traits: &str,
    ) -> String {
        let edges = r#"{"top":0,"left":0,"bottom":0,"right":0}"#;
        format!(r#"{{"kind":"surroundings","safeArea":{edges},{look},"traits":[{traits}]}}"#)
    }

    #[gpui::test]
    fn dark_and_the_size_of_text_change_everything_at_once(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for (look, scale, system) in [
            (r#""dark":true,"textScale":1.2"#, 1.2, Appearance::Dark),
            (r#""dark":false,"textScale":1"#, 1.0, Appearance::Light),
        ] {
            opened.tell(&surroundings(look, ""));
            assert_eq!(opened.scheme(), Some(Scheme::Auto), "iOS leads");
            let theme = opened.window.update(|window, cx| Theme::of(window, cx));
            assert_eq!(theme.appearance(), system);
            assert!((theme.ui_scale() - scale).abs() < 0.01, "{scale}");
        }
    }

    #[gpui::test]
    fn the_chosen_look_outlasts_what_the_device_says(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for (mode, scheme, worn) in [
            ("dark", Scheme::Dark, Appearance::Dark),
            ("light", Scheme::Light, Appearance::Light),
            ("system", Scheme::Auto, Appearance::Dark),
        ] {
            opened.choose(None, Some(mode));
            opened.tell(&surroundings(r#""dark":true,"textScale":1"#, ""));
            assert_eq!(opened.scheme(), Some(scheme), "{mode}");
            let theme = opened.window.update(|window, cx| Theme::of(window, cx));
            assert_eq!(theme.appearance(), worn, "{mode}");
        }
    }

    #[gpui::test]
    fn the_status_bar_is_told_once_what_it_stands_on(cx: &mut TestAppContext) {
        use Appearance::{Dark, Light};
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!(opened.grounds(), [Light], "as it opens");
        let cases: [(bool, &[Appearance]); 4] = [
            (true, &[Light, Dark]),
            (true, &[Light, Dark]),
            (false, &[Light, Dark, Light]),
            (false, &[Light, Dark, Light]),
        ];
        for (dark, told) in cases {
            opened.tell(&surroundings(
                &format!(r#""dark":{dark},"textScale":1"#),
                "",
            ));
            assert_eq!(opened.grounds(), told, "the device");
        }
        opened.choose(None, Some("dark"));
        assert_eq!(opened.grounds(), [Light, Dark, Light, Dark], "the settings");
    }

    #[gpui::test]
    fn with_less_motion_a_page_is_there_at_once(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(&surroundings(
            r#""dark":false,"textScale":1"#,
            r#""reducedMotion""#,
        ));
        opened.hear_outcome("chat");
        assert_eq!(opened.standing(), (Page::Thread, 0));
        assert_eq!(opened.left_of("page-thread"), px(0.0));
    }
}
