mod grammars;
mod highlight;
pub(crate) mod highlight_name;

use gpui::{App, Hsla};
use gpui_kit::component::{Theme as KitTheme, ThemeMode as KitMode};
use std::sync::Arc;

use gpui_kit::component::highlighter::HighlightThemeStyle;
use highlight::highlight_style;
use ui::{Appearance, Surface, Theme, Themes};

pub(crate) fn follow_shell(cx: &mut App) {
    if let Err(error) = grammars::register() {
        tracing::warn!("editor highlight queries: {error}");
    }
    cx.observe_global::<Themes>(install).detach();
    cx.defer(install);
}

pub(crate) fn ink(cx: &App) -> Hsla {
    let theme = KitTheme::global(cx);
    theme
        .highlight_theme
        .style
        .editor_foreground
        .unwrap_or(theme.foreground)
}

fn install(cx: &mut App) {
    if !cx.has_global::<Themes>() {
        return;
    }
    let mode = match Theme::app(cx).appearance() {
        Appearance::Light => KitMode::Light,
        Appearance::Dark => KitMode::Dark,
    };
    let style = style_of(&Theme::app(cx));
    if style.as_ref().is_ok_and(|style| wears(cx, mode, style)) {
        return;
    }
    KitTheme::change(mode, None, cx);
    repaint(style, cx);
}

fn style_of(theme: &Theme) -> Result<HighlightThemeStyle, serde_json::Error> {
    let palette = theme.palette(Surface::Window);
    let mut style = highlight_style(&palette)?;
    style.editor_background = Some(theme.behind_code());
    style.editor_gutter_background = Some(palette.pane_background());
    Ok(style)
}

fn repaint<E: std::fmt::Display>(
    style: Result<HighlightThemeStyle, E>,
    cx: &mut App,
) {
    match style {
        Ok(style) => paint_with(style, cx),
        Err(error) => tracing::warn!("editor highlight colours: {error}"),
    }
}

fn wears(
    cx: &App,
    mode: KitMode,
    style: &HighlightThemeStyle,
) -> bool {
    let kit = KitTheme::global(cx);
    kit.is_dark() == mode.is_dark() && kit.highlight_theme.style == *style
}

fn paint_with(
    style: HighlightThemeStyle,
    cx: &mut App,
) {
    KitTheme::update(cx, |theme| {
        let mut highlight = (*theme.highlight_theme).clone();
        highlight.style = style;
        theme.highlight_theme = Arc::new(highlight);
    });
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{TestAppContext, rgba};
    use ui::{SpaceLook, SpaceTint, ThemeMode, Vibrancy};

    use super::*;

    fn drawn_dark(theme: &KitTheme) -> (bool, bool) {
        (theme.is_dark(), theme.highlight_theme.appearance.is_dark())
    }

    fn painted_and_projected(cx: &App) -> (HighlightThemeStyle, HighlightThemeStyle) {
        let painted = KitTheme::global(cx).highlight_theme.style.clone();
        (painted, style_of(&Theme::app(cx)).unwrap())
    }

    #[gpui::test]
    fn the_editor_paints_develop_s_token_colours_in_either_mode(cx: &mut TestAppContext) {
        cx.update(|cx| {
            Theme::default().install(cx);
            crate::init(cx);
        });
        for mode in [ThemeMode::Dark, ThemeMode::Light] {
            cx.update(|cx| Theme::default().with_mode(mode).install(cx));
            let (painted, expected) = cx.read(painted_and_projected);
            assert_eq!(painted, expected, "{mode:?}");
        }
    }

    #[gpui::test]
    fn the_editor_s_ink_reads_on_its_light_or_dark_ground(cx: &mut TestAppContext) {
        const CASES: [(ThemeMode, bool); 2] = [(ThemeMode::Dark, true), (ThemeMode::Light, false)];
        cx.update(|cx| {
            Theme::default().install(cx);
            crate::init(cx);
        });
        for (mode, light_ink) in CASES {
            cx.update(|cx| Theme::default().with_mode(mode).install(cx));
            assert_eq!(cx.read(|cx| ink(cx).l > 0.5), light_ink, "{mode:?}");
        }
    }

    #[gpui::test]
    fn a_shell_theme_installed_in_the_update_that_starts_the_editor_is_followed(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| {
            Theme::default().with_mode(ThemeMode::Light).install(cx);
            crate::init(cx);
            Theme::default().with_mode(ThemeMode::Dark).install(cx);
        });
        assert_eq!(cx.read(|cx| drawn_dark(KitTheme::global(cx))), (true, true));
    }

    #[gpui::test]
    fn a_tint_leaves_the_editor_s_theme_alone(cx: &mut TestAppContext) {
        let changes = Rc::new(Cell::new(0));
        let seen = Rc::clone(&changes);
        cx.update(|cx| {
            Theme::default().with_mode(ThemeMode::Light).install(cx);
            crate::init(cx);
        });
        cx.update(|cx| {
            cx.observe_global::<KitTheme>(move |_| seen.set(seen.get() + 1))
                .detach();
        });
        let tint = SpaceTint::of(rgba(0x3366_99ff), Appearance::Dark).with_pane_alpha(0.5);
        let window = cx.add_empty_window();
        window.update(|window, cx| {
            Theme::wear(window.window_handle().window_id(), SpaceLook::new(tint), cx);
        });
        assert_eq!(changes.get(), 0, "its colours are the same");
        cx.update(|cx| Theme::app(cx).with_mode(ThemeMode::Dark).install(cx));
        assert!(changes.get() > 0, "dark mode changes them");
    }

    #[gpui::test]
    fn the_editor_theme_follows_the_shell_s_light_and_dark_switch(cx: &mut TestAppContext) {
        const CASES: [(ThemeMode, bool); 3] = [
            (ThemeMode::Light, false),
            (ThemeMode::Dark, true),
            (ThemeMode::Light, false),
        ];
        cx.update(|cx| {
            Theme::default().install(cx);
            crate::init(cx);
        });
        for (mode, dark) in CASES {
            cx.update(|cx| Theme::default().with_mode(mode).install(cx));
            assert_eq!(
                cx.read(|cx| drawn_dark(KitTheme::global(cx))),
                (dark, dark),
                "{mode:?}"
            );
        }
    }

    #[gpui::test]
    fn the_editor_s_ground_is_the_shell_s_pane_background_in_either_mode(cx: &mut TestAppContext) {
        cx.update(|cx| {
            Theme::default().install(cx);
            crate::init(cx);
        });
        for mode in [ThemeMode::Dark, ThemeMode::Light] {
            cx.update(|cx| Theme::default().with_mode(mode).install(cx));
            let pane = cx.read(|cx| Theme::app(cx).palette(Surface::Window).pane_background());
            let drawn = cx.read(|cx| KitTheme::global(cx).highlight_theme.style.editor_background);
            assert_eq!(drawn, Some(pane), "{mode:?}");
        }
    }

    #[gpui::test]
    fn code_lies_on_the_space_of_a_veiled_page_and_slides_under_its_numbers(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| {
            Theme::default().install(cx);
            crate::init(cx);
        });
        let paper = cx.read(|cx| Theme::app(cx).palette(Surface::Window).pane_background());
        let clear = paper.opacity(0.0).a;
        for (vibrancy, alpha) in [(Vibrancy::Veiled, clear), (Vibrancy::None, 1.0)] {
            cx.update(|cx| Theme::app(cx).with_vibrancy(vibrancy).install(cx));
            let style = cx.read(|cx| KitTheme::global(cx).highlight_theme.style.clone());
            let ground = style.editor_background.map(|ground| ground.a);
            assert_eq!(ground, Some(alpha), "{vibrancy:?}");
            assert_eq!(style.editor_gutter_background, Some(paper), "{vibrancy:?}");
        }
    }
}
