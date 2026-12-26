mod space_look;
mod worn;

use std::collections::HashMap;

use gpui::{App, Global, Window, WindowId};

pub use space_look::SpaceLook;
use worn::Worn;

use crate::foundation::design::theme::Theme;

#[derive(Debug, Default)]
pub struct Themes {
    app: Theme,
    worn: HashMap<WindowId, Worn>,
}

impl Global for Themes {}

impl Theme {
    #[must_use]
    pub fn of(
        window: &Window,
        cx: &App,
    ) -> Self {
        Self::in_window(window.window_handle().window_id(), cx)
    }

    #[must_use]
    pub fn in_window(
        window: WindowId,
        cx: &App,
    ) -> Self {
        let themes = cx.global::<Themes>();
        themes
            .space_of(window)
            .map_or(themes.app, |look| themes.app.wearing(look))
    }

    #[must_use]
    pub fn app(cx: &App) -> Self {
        cx.global::<Themes>().app
    }

    pub fn install(
        self,
        cx: &mut App,
    ) {
        Themes::update(cx, |themes| themes.app = self.unworn());
    }

    pub fn wear(
        window: WindowId,
        look: SpaceLook,
        cx: &mut App,
    ) {
        Themes::update(cx, |themes| {
            themes.worn.insert(window, Worn::Space(look));
        });
    }

    pub(crate) fn follow(
        window: WindowId,
        owner: WindowId,
        cx: &mut App,
    ) {
        Themes::update(cx, |themes| {
            themes.worn.insert(window, Worn::Follows(owner));
        });
    }
}

impl Themes {
    fn space_of(
        &self,
        window: WindowId,
    ) -> Option<SpaceLook> {
        match self.worn.get(&window)? {
            Worn::Space(look) => Some(*look),
            Worn::Follows(owner) => self.space_of(*owner),
        }
    }

    fn update(
        cx: &mut App,
        change: impl FnOnce(&mut Self),
    ) {
        if !cx.has_global::<Self>() {
            cx.on_window_closed(Self::forget).detach();
            cx.set_global(Self::default());
        }
        change(cx.global_mut::<Self>());
        cx.refresh_windows();
    }

    fn forget(
        cx: &mut App,
        window: WindowId,
    ) {
        cx.global_mut::<Self>().worn.remove(&window);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        Background, Context, IntoElement, Render, Styled as _, TestAppContext, VisualTestContext,
        div, rgb,
    };

    use super::*;
    use crate::foundation::{Appearance, SpaceTint, Surface, ThemeMode};

    struct Swatch;

    impl Render for Swatch {
        fn render(
            &mut self,
            window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let primary = Theme::of(window, cx).palette(Surface::Window).primary();
            div().size_full().bg(primary)
        }
    }

    fn two_windows(cx: &mut TestAppContext) -> [VisualTestContext; 2] {
        cx.update(|cx| Theme::default().install(cx));
        [(); 2].map(|()| {
            let (_, window) = cx.add_window_view(|_, _| Swatch);
            let handle = window.update(|window, _| window.window_handle());
            VisualTestContext::from_window(handle, cx)
        })
    }

    fn id_of(window: &mut VisualTestContext) -> WindowId {
        window.update(|window, _| window.window_handle().window_id())
    }

    fn painted(window: &mut VisualTestContext) -> Vec<Background> {
        window.run_until_parked();
        window.update(|window, _| {
            let quads = window.rendered_scene().quads.iter();
            quads.map(|quad| quad.background).collect()
        })
    }

    fn tint(color: u32) -> SpaceTint {
        SpaceTint::of(rgb(color), Appearance::Dark)
    }

    #[gpui::test]
    fn each_window_paints_the_space_it_wears(cx: &mut TestAppContext) {
        let [mut first, mut second] = two_windows(cx);
        let (one, two) = (id_of(&mut first), id_of(&mut second));
        let (blue, red) = (tint(0x0033_6699), tint(0x0099_3333));
        cx.update(|cx| Theme::wear(one, SpaceLook::new(blue), cx));
        cx.update(|cx| Theme::wear(two, SpaceLook::new(red), cx));
        let worn = |tint| {
            Background::from(
                Theme::default()
                    .with_tint(tint)
                    .palette(Surface::Window)
                    .primary(),
            )
        };
        assert_eq!(painted(&mut first), [worn(blue)]);
        assert_eq!(painted(&mut second), [worn(red)]);
        cx.update(|cx| Theme::wear(one, SpaceLook::new(red), cx));
        assert_eq!(painted(&mut first), [worn(red)]);
        assert_eq!(painted(&mut second), [worn(red)]);
        cx.update(|cx| Theme::wear(two, SpaceLook::new(blue), cx));
        assert_eq!(painted(&mut first), [worn(red)], "untouched");
    }

    #[gpui::test]
    fn the_app_wide_mode_reaches_every_window_under_its_own_space(cx: &mut TestAppContext) {
        let [mut first, mut second] = two_windows(cx);
        let (one, two) = (id_of(&mut first), id_of(&mut second));
        let (blue, red) = (tint(0x0033_6699), tint(0x0099_3333));
        cx.update(|cx| Theme::wear(one, SpaceLook::new(blue), cx));
        cx.update(|cx| Theme::wear(two, SpaceLook::new(red), cx));
        cx.update(|cx| Theme::app(cx).with_mode(ThemeMode::Light).install(cx));
        let light = Theme::default().with_mode(ThemeMode::Light);
        assert_eq!(
            cx.update(|cx| Theme::in_window(one, cx)),
            light.with_tint(blue)
        );
        assert_eq!(
            cx.update(|cx| Theme::in_window(two, cx)),
            light.with_tint(red)
        );
        assert_eq!(cx.update(|cx| Theme::app(cx)), light);
    }

    #[gpui::test]
    fn a_window_wearing_no_space_paints_the_app_s_look(cx: &mut TestAppContext) {
        let [mut first, mut second] = two_windows(cx);
        let one = id_of(&mut first);
        let plain = Background::from(Theme::default().palette(Surface::Window).primary());
        cx.update(|cx| Theme::wear(one, SpaceLook::new(tint(0x0033_6699)), cx));
        assert_ne!(painted(&mut first), [plain]);
        assert_eq!(painted(&mut second), [plain]);
    }

    #[gpui::test]
    fn a_closed_window_s_look_is_released(cx: &mut TestAppContext) {
        cx.update(|cx| Theme::default().install(cx));
        let window = cx.add_empty_window();
        let id = window.update(|window, _| window.window_handle().window_id());
        window.update(|_, cx| Theme::wear(id, SpaceLook::new(tint(0x0033_6699)), cx));
        let worn = |cx: &App| cx.global::<Themes>().worn.contains_key(&id);
        assert!(window.update(|_, cx| worn(cx)));
        window.update(|window, _| window.remove_window());
        window.run_until_parked();
        assert!(!window.read(worn));
    }
}
