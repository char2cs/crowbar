use gpui::{Pixels, px};
use ui::Easing;
use ui::text_size;

pub(crate) const SPACE_XS: Pixels = px(4.0);
pub(crate) const SPACE_SM: Pixels = px(6.0);
pub(crate) const SPACE_MD: Pixels = px(8.0);
pub(crate) const SPACE_LG: Pixels = px(12.0);
pub(crate) const SPACE_XL: Pixels = px(24.0);

pub(crate) const TEXT_MICRO: gpui::Rems = text_size::of(10.0);
pub(crate) const SCALED_SMALL: gpui::Rems = text_size::of(12.0);
pub(crate) const SCALED_BODY: gpui::Rems = text_size::of(13.0);
pub(crate) const SCALED_LARGE: gpui::Rems = text_size::of(14.0);

pub(crate) const ICON_TINY: Pixels = px(10.0);
pub(crate) const ICON_SMALL: Pixels = px(12.0);
pub(crate) const ICON_MEDIUM: Pixels = px(14.0);
pub(crate) const ICON_LARGE: Pixels = px(16.0);

#[cfg(target_os = "macos")]
pub(crate) const TRAFFIC_LIGHT_INSET: f32 = 78.0;
#[cfg(not(target_os = "macos"))]
pub(crate) const TRAFFIC_LIGHT_INSET: f32 = 8.0;
pub(crate) const HEADER_HEIGHT: f32 = 44.0;
pub(crate) const PEEK_INSET: f32 = 8.0;
pub(crate) const FOOT_HEIGHT: f32 = 48.0;
pub(crate) const RAIL_WIDTH: f32 = 110.0;
pub(crate) const READOUT_HEIGHT: f32 = 40.0;
pub(crate) const ROW_HEIGHT: f32 = 36.0;
pub(crate) const ROW_MARGIN_X: f32 = 6.0;
pub(crate) const ROW_MARGIN_Y: f32 = 2.0;

pub(crate) fn row_height(ui_scale: f32) -> f32 {
    ROW_HEIGHT * ui_scale.max(1.0)
}

pub(crate) const REASON_LINE: f32 = 16.0;

pub(crate) fn reason_height(
    lines: u8,
    ui_scale: f32,
) -> f32 {
    f32::from(lines) * REASON_LINE * ui_scale.max(1.0)
}

pub(crate) fn row_pitch(ui_scale: f32) -> f32 {
    row_height(ui_scale) + 2.0 * ROW_MARGIN_Y
}

pub(crate) const INDENT_STEP: f32 = 14.0;
pub(crate) const HANDLE_HIT: f32 = 8.0;

pub(crate) const ZEN_SLIDE: Easing = Easing::Samples(&[
    0.000, 0.054, 0.171, 0.306, 0.438, 0.555, 0.654, 0.734, 0.799, 0.849, 0.888, 0.918, 0.941,
    0.958, 0.970, 0.980, 0.986, 0.992, 0.995, 0.998, 1.000,
]);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_row_grows_with_a_larger_ui_scale_and_never_shrinks() {
        const CASES: &[(f32, f32)] = &[(0.5, 36.0), (1.0, 36.0), (1.5, 54.0)];
        for &(scale, height) in CASES {
            assert!((row_height(scale) - height).abs() < 1e-4, "{scale}");
            assert!(
                (row_pitch(scale) - height - 4.0).abs() < 1e-4,
                "{scale} with its margins"
            );
        }
    }
}
