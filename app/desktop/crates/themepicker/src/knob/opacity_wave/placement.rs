use gpui::{
    Bounds, LineCap, LineJoin, Path, PathBuilder, PathStyle, Pixels, Point, StrokeOptions, point,
    px,
};

use crate::knob::opacity_wave::wave_path::WavePath;

const VIEW_WIDTH: f32 = 455.0;
pub(super) const MIDDLE: f32 = 27.395;
const STRETCH: f32 = 1.32;
const OUTSET_SHARE: f32 = 0.11;
const OUTSET: f32 = 1.0;
const STROKE: f32 = 8.0;

#[derive(Debug, Clone, Copy)]
pub(super) struct Placement {
    origin: Point<Pixels>,
    unit: f32,
}

impl Placement {
    pub(super) fn within(bounds: Bounds<Pixels>) -> Self {
        let width = f32::from(bounds.size.width);
        let left = bounds.left() - px(OUTSET + OUTSET_SHARE * width);
        Self {
            origin: point(left, bounds.center().y),
            unit: STRETCH * width / VIEW_WIDTH,
        }
    }

    pub(super) fn at(
        self,
        [x, y]: [f32; 2],
    ) -> Point<Pixels> {
        self.origin + point(px(x * self.unit), px((y - MIDDLE) * self.unit))
    }

    pub(super) fn stroke(
        self,
        path: &WavePath,
    ) -> Option<Path> {
        let width = STROKE * self.unit;
        let options = StrokeOptions {
            line_width: width,
            line_cap: LineCap::Round,
            line_join: LineJoin::Round,
            ..StrokeOptions::default()
        };
        let mut builder = PathBuilder::stroke(px(width)).with_style(PathStyle::Stroke(options));
        builder.move_to(self.at(path.start));
        for &[first, second, end] in &path.curves {
            builder.cubic_bezier_to(self.at(end), self.at(first), self.at(second));
        }
        builder.build().ok()
    }
}

#[cfg(test)]
mod tests {
    use gpui::size;

    use super::*;
    use crate::knob::opacity_wave::wave_path::{SPAN, wave};

    #[test]
    fn the_wave_spans_the_slider_as_zens_svg_does() {
        let bounds = Bounds::new(point(px(100.0), px(20.0)), size(px(250.0), px(55.0)));
        let placement = Placement::within(bounds);
        let [left, right] = SPAN.map(|x| f32::from(placement.at([x, MIDDLE]).x));
        assert!((left - 108.75).abs() < 0.1, "left {left}");
        assert!((right - 337.7).abs() < 0.1, "right {right}");
        assert_eq!(placement.at([0.0, MIDDLE]).y, px(47.5), "centred");
        assert!(placement.stroke(&wave(0.5)).is_some(), "drawable");
    }
}
