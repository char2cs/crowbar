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
        let theme = theme.with_contrast(surroundings.contrast);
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
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{Pixels, TestAppContext, px};
    use sheet::{Color, Frame, Request, Scheme};
    use sidebar::DemoShell;
    use stage::Page;
    use ui::{Contrast, Readout};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open, open_with};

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

    fn quiet(opened: &Opened) -> Option<Color> {
        opened.spoken.last(|said| match said {
            Request::Look { colors, .. } => Some(colors.quiet),
            _ => None,
        })
    }

    #[gpui::test]
    fn more_contrast_reaches_the_pages_and_swift_while_the_app_runs(cx: &mut TestAppContext) {
        const LOOK: &str = r#""dark":false,"textScale":1"#;
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let usual = quiet(&opened);
        opened.tell(&surroundings(LOOK, r#""increasedContrast""#));
        let theme = opened.window.update(|window, cx| Theme::of(window, cx));
        assert_eq!(theme.contrast(), Contrast::Increased);
        assert_ne!(quiet(&opened), usual);
        opened.tell(&surroundings(LOOK, ""));
        assert_eq!(quiet(&opened), usual);
    }

    type Stood = (Vec<(String, [Pixels; 4])>, Option<Frame>);

    fn grow(
        opened: &mut Opened,
        scale: f32,
    ) {
        let look = format!(r#""dark":false,"textScale":{scale}"#);
        opened.tell(&surroundings(&look, ""));
    }

    fn stood(opened: &mut Opened) -> Stood {
        let parts = opened.window.update(Readout::of).into_iter();
        let frames = parts.map(|part| {
            let (at, size) = (part.frame.origin, part.frame.size);
            (part.id.into(), [at.x, at.y, size.width, size.height])
        });
        let capsule = opened.capsule().map(|capsule| capsule.frame);
        (frames.collect(), capsule)
    }

    fn on_the(
        cx: &mut TestAppContext,
        (page, scale): (Page, f32),
    ) -> Opened {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::on_down_host());
        grow(&mut opened, scale);
        opened.wait(Duration::from_millis(500));
        if page > Page::Threads {
            opened.hear_outcome("chat");
            opened.settle();
        }
        if page > Page::Thread {
            opened.press("open-code-thread");
            opened.settle();
            opened.at_the_desk(|desk, cx| desk.open_file("a.rs", cx));
            opened.settle();
        }
        if page > Page::Code {
            opened.press("open-files-code");
            opened.settle();
        }
        opened
    }

    #[gpui::test]
    fn a_new_size_of_text_reaches_every_page_as_a_fresh_start_would(cx: &mut TestAppContext) {
        for page in [Page::Threads, Page::Thread, Page::Code, Page::Files] {
            let mut opened = on_the(cx, (page, 1.0));
            let before = stood(&mut opened);
            grow(&mut opened, Theme::LARGEST_TEXT_SCALE);
            let grown = stood(&mut opened);
            assert_ne!(grown, before, "{page:?}");
            grow(&mut opened, 1.0);
            assert_eq!(stood(&mut opened), before, "{page:?} and back");
            let mut fresh = on_the(cx, (page, Theme::LARGEST_TEXT_SCALE));
            assert_eq!(stood(&mut fresh), grown, "{page:?} from the start");
        }
    }

    #[gpui::test]
    fn the_threads_grow_with_the_header_over_them(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let plain = opened.part("row inv demo").size.height;
        for scale in [Theme::LARGEST_TEXT_SCALE, 1.0] {
            grow(&mut opened, scale);
            let (button, row) = (opened.part("hosts"), opened.part("row inv demo"));
            let space = opened.part("space inv");
            assert!((row.size.height - plain * scale).abs() < px(1.0), "{scale}");
            assert!(button.bottom() <= row.top(), "{scale}");
            let apart = (button.center().y - space.center().y).abs();
            assert!(apart <= px(1.0), "{scale}");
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
