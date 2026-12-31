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

    #[gpui::test]
    fn the_kit_wears_the_families_of_the_theme(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui installs");
            editorview::init(cx);
            wear_in_kit(cx);
            let kit = KitTheme::global(cx);
            assert_eq!(kit.font_family, ui::font::UI_FAMILY);
            assert_eq!(kit.mono_font_family, ui::font::MONO_FAMILY);
        });
    }
}
