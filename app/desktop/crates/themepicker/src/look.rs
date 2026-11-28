mod raster;

pub(crate) use raster::{blit, device_side, square};

use gpui::{App, Pixels, Rgba, rgba};
use gradient::Rgb;
use ui::{Appearance, Palette, Surface, Theme};

const BYTE: f32 = 255.0;

pub(crate) type Tone = [u32; 2];

pub(crate) const FIELD_FILL: Tone = [0x0000_000d, 0xffff_ff08];
pub(crate) const GROUND_DOT: Tone = [0x0000_001a, 0xffff_ff0d];
pub(crate) const ICON_INK: Tone = [0x0000_00b3, 0xffff_ffe6];
pub(crate) const HOVER_FILL: Tone = [0x0000_001a, 0xffff_ff1a];
pub(crate) const DOT_RING: Tone = [0x0000_0000, 0x0000_001a];
pub(crate) const SWATCH_SHADOW: Tone = [0x0000_001a, 0x0000_001a];
pub(crate) const TRACK_FILL: Tone = [0x0000_001a, 0xffff_ff1a];
pub(crate) const WAVE_STRONG: Tone = [0x5a5a_5aff, 0xa1a1_a1ff];
pub(crate) const WAVE_FAINT: Tone = [0x4d4d_4d80, 0xa1a1_a180];
pub(crate) const THUMB_FILL: Tone = [0x0000_00ff, 0xffff_ffff];
pub(crate) const TICK_FILL: Tone = [0x0000_004d, 0xffff_ff4d];
pub(crate) const DISC_SHEEN: Tone = [0x0000_001a, 0xffff_ff1a];
pub(crate) const HANDLE_FILL: Tone = [0x7575_75ff, 0xd1d1_d1ff];

pub(crate) const CARD_WIDTH: f32 = 364.0;
pub(crate) const CARD_SPACE: f32 = 10.0;
pub(crate) const FIELD_SIDE: f32 = 342.0;
pub(crate) const BUTTON_SIDE: f32 = 30.0;
pub(crate) const BUTTON_GAP: f32 = 5.0;
pub(crate) const CARET_SIDE: f32 = 28.0;
pub(crate) const ICON_SIDE: f32 = 16.0;

#[derive(Debug, Clone, Copy)]
pub(crate) struct Look {
    appearance: Appearance,
    palette: Palette,
    family: &'static str,
}

impl Look {
    pub(crate) fn of(cx: &App) -> Self {
        let theme = Theme::of(cx);
        Self {
            appearance: theme.appearance(),
            palette: theme.palette(Surface::Window),
            family: theme.ui_family(),
        }
    }

    pub(crate) fn appearance(self) -> Appearance {
        self.appearance
    }

    pub(crate) fn palette(&self) -> &Palette {
        &self.palette
    }

    pub(crate) fn family(self) -> &'static str {
        self.family
    }

    pub(crate) fn tone(
        self,
        [light, dark]: Tone,
    ) -> Rgba {
        match self.appearance {
            Appearance::Light => rgba(light),
            Appearance::Dark => rgba(dark),
        }
    }
}

pub(crate) fn narrow(value: f64) -> f32 {
    f32::from(Pixels::from(value))
}

pub(crate) fn color_of(color: Rgb) -> Rgba {
    let [r, g, b] = color.channels().map(|channel| f32::from(channel) / BYTE);
    Rgba { r, g, b, a: 1.0 }
}

pub(crate) fn translucent(color: gradient::Rgba) -> Rgba {
    let [r, g, b] = color
        .channels()
        .map(|channel| narrow(channel / f64::from(BYTE)));
    Rgba {
        r,
        g,
        b,
        a: narrow(color.alpha()),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::ThemeMode;

    use super::*;

    #[gpui::test]
    fn each_appearance_takes_its_own_tone(cx: &mut TestAppContext) {
        const CASES: &[(ThemeMode, u32)] = &[
            (ThemeMode::Light, 0x0000_00b3),
            (ThemeMode::Dark, 0xffff_ffe6),
        ];
        cx.update(|cx| ui::init(cx).expect("fonts"));
        for &(mode, ink) in CASES {
            cx.update(|cx| Theme::default().with_mode(mode).install(cx));
            let look = cx.update(|cx| Look::of(cx));
            assert_eq!(look.tone(ICON_INK), rgba(ink), "{mode:?}");
        }
    }

    #[test]
    fn a_custom_colour_keeps_its_alpha() {
        let custom = gradient::CustomColor::parse("#ff003380", 1.0).expect("a colour");
        let shown = translucent(custom.color());
        assert_eq!(shown, rgba(0xff00_3380), "{shown:?}");
    }

    #[test]
    fn a_dot_colour_is_opaque() {
        let shown = color_of(Rgb::from([255, 0, 51]));
        assert_eq!(shown, rgba(0xff00_33ff), "{shown:?}");
    }
}
