mod appearance;
mod color_mix;
mod focus_ring;
mod palette;
mod scaled_text;
mod signals;
mod space_tint;
mod surface;
mod surface_palettes;
mod theme_mode;
mod vibrancy;
mod with;

pub use appearance::Appearance;
pub(crate) use color_mix::mix;
pub use focus_ring::focus_ring;
pub use palette::Palette;
pub use scaled_text::ScaledText;
pub use space_tint::SpaceTint;
pub use surface::Surface;
pub use theme_mode::ThemeMode;
pub use vibrancy::Vibrancy;

use gpui::{App, Global};

use crate::foundation::tokens::font::{HEADING_FAMILY, MONO_FAMILY, UI_FAMILY};

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Theme {
    pub(crate) tint: Option<SpaceTint>,
    pub(crate) crossfade: Option<(SpaceTint, f32)>,
    pub(crate) mode: ThemeMode,
    pub(crate) system: Appearance,
    pub(crate) ui_scale: f32,
    pub(crate) vibrancy: Vibrancy,
    pub(crate) ui_family: Option<&'static str>,
    pub(crate) heading_family: Option<&'static str>,
    pub(crate) mono_family: Option<&'static str>,
}

impl Global for Theme {}

impl Default for Theme {
    fn default() -> Self {
        Self {
            tint: None,
            crossfade: None,
            mode: ThemeMode::default(),
            system: Appearance::default(),
            ui_scale: 1.0,
            vibrancy: Vibrancy::None,
            ui_family: None,
            heading_family: None,
            mono_family: None,
        }
    }
}

impl Theme {
    pub fn of(cx: &App) -> &Self {
        cx.global::<Self>()
    }

    pub fn install(
        self,
        cx: &mut App,
    ) {
        cx.set_global(self);
        cx.refresh_windows();
    }

    pub fn tint(&self) -> Option<SpaceTint> {
        self.tint
    }

    pub fn vibrancy(&self) -> Vibrancy {
        self.vibrancy
    }

    pub fn mode(&self) -> ThemeMode {
        self.mode
    }

    pub fn appearance(&self) -> Appearance {
        self.mode.resolve(self.system)
    }

    pub fn ui_scale(&self) -> f32 {
        self.ui_scale
    }

    pub fn ui_family(&self) -> &'static str {
        self.ui_family.unwrap_or(UI_FAMILY)
    }

    pub fn heading_family(&self) -> &'static str {
        self.heading_family.unwrap_or(HEADING_FAMILY)
    }

    pub fn mono_family(&self) -> &'static str {
        self.mono_family.unwrap_or(MONO_FAMILY)
    }
}

#[cfg(test)]
mod tests {
    use gpui::rgb;

    use super::*;

    #[test]
    fn system_mode_follows_the_os() {
        let dark = Theme::default().with_system(Appearance::Dark);
        let light = dark.with_system(Appearance::Light);
        assert_eq!(dark.appearance(), Appearance::Dark);
        assert_eq!(light.appearance(), Appearance::Light);
        assert_ne!(
            dark.palette(Surface::Window),
            light.palette(Surface::Window)
        );
    }

    #[test]
    fn it_reports_the_tint_and_the_vibrancy_it_was_given() {
        let plain = Theme::default();
        assert_eq!((plain.tint(), plain.vibrancy()), (None, Vibrancy::None));
        let tint = SpaceTint::of(rgb(0x0033_6699), Appearance::Dark);
        let worn = plain.with_tint(tint).with_vibrancy(Vibrancy::Translucent);
        assert_eq!(
            (worn.tint(), worn.vibrancy()),
            (Some(tint), Vibrancy::Translucent)
        );
    }
}
