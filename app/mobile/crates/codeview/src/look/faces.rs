use gpui::App;
use gpui_kit::component::Theme as KitTheme;
use ui::Theme;

pub(crate) fn wear_in_kit(cx: &mut App) {
    let theme = Theme::app(cx);
    let (words, code) = (theme.ui_family(), theme.mono_family());
    let worn = KitTheme::global(cx);
    if worn.font_family == words && worn.mono_font_family == code {
        return;
    }
    KitTheme::update(cx, |kit| {
        kit.font_family = words.into();
        kit.mono_font_family = code.into();
    });
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn every_family_is_the_theme_s_and_follows_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for family in [ui::font::MONO_FAMILY, "Another Mono"] {
            screen.cx.update(|_, cx| {
                Theme::app(cx).with_mono_family(family).install(cx);
            });
            screen.settle();
            let kit = screen.cx.update(|_, cx| KitTheme::global(cx).clone());
            assert_eq!(kit.font_family, ui::font::UI_FAMILY);
            assert_eq!(kit.mono_font_family, family);
            assert_eq!(screen.terminal_family(), family);
        }
    }

    #[gpui::test]
    fn a_family_of_the_settings_reaches_no_terminal(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let mut choices = crate::Choices::default();
        choices.terminal.font_family = "Not On This Phone".to_owned();
        choices.terminal.font_size = 20.0;
        screen.choose(choices);
        assert_eq!(screen.terminal_family(), ui::font::MONO_FAMILY);
    }
}
