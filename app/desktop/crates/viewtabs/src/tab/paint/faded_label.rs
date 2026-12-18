use gpui::{
    App, Bounds, ContentMask, Element, ElementId, GlobalElementId, InspectorElementId, LayoutId,
    Pixels, ShapedLine, SharedString, Style, TextAlign, TextRun, Window, point, px, relative, size,
};

use crate::strip_facts::span::Span;

const FADE: f32 = 14.0;
const STEPS: u8 = 7;

pub(crate) struct FadedLabel {
    text: SharedString,
}

impl FadedLabel {
    pub(crate) fn new(text: &str) -> Self {
        Self {
            text: text.replace('\n', " ").into(),
        }
    }

    fn shaped(
        &self,
        alpha: f32,
        window: &Window,
    ) -> ShapedLine {
        let style = window.text_style();
        let run = TextRun {
            color: style.color.opacity(alpha),
            ..style.to_run(self.text.len())
        };
        let font_size = style.font_size.to_pixels(window.rem_size());
        window
            .text_system()
            .shape_line(self.text.clone(), font_size, &[run], None)
    }
}

impl Element for FadedLabel {
    type RequestLayoutState = ();
    type PrepaintState = ();

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static core::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        cx: &mut App,
    ) -> (LayoutId, ()) {
        let mut style = Style::default();
        style.size.width = relative(1.0).into();
        let line = window.text_style().line_height_in_pixels(window.rem_size());
        style.size.height = line.into();
        (window.request_layout(style, [], cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut (),
        _: &mut Window,
        _: &mut App,
    ) {
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        let whole = self.shaped(1.0, window);
        if whole.width <= bounds.size.width - px(FADE) {
            paint_line(&whole, bounds, window, cx);
            return;
        }
        for (band, alpha) in bands(f32::from(bounds.size.width)) {
            let line = self.shaped(alpha, window);
            paint_band(&line, (bounds, band), window, cx);
        }
    }
}

fn paint_band(
    line: &ShapedLine,
    at: (Bounds<Pixels>, Span),
    window: &mut Window,
    cx: &mut App,
) {
    let (bounds, band) = at;
    let origin = point(bounds.left() + px(band.x), bounds.top());
    let mask = ContentMask {
        bounds: Bounds::new(origin, size(px(band.width), bounds.size.height)),
    };
    window.with_content_mask(Some(mask), |window| {
        paint_line(line, bounds, window, cx);
    });
}

fn paint_line(
    line: &ShapedLine,
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let height = bounds.size.height;
    let painted = line.paint(bounds.origin, height, TextAlign::Left, None, window, cx);
    if let Err(error) = painted {
        tracing::warn!(%error, "painting a tab label failed");
    }
}

fn bands(width: f32) -> impl Iterator<Item = (Span, f32)> {
    let start = (width - FADE).max(0.0);
    let step = (width - start) / f32::from(STEPS);
    let solid = Span {
        x: 0.0,
        width: start,
    };
    let fading = (0..STEPS).map(move |index| {
        let at = f32::from(index);
        let alpha = 1.0 - (2.0 * at + 1.0) / (2.0 * f32::from(STEPS));
        let x = start + at * step;
        (Span { x, width: step }, alpha)
    });
    std::iter::once((solid, 1.0)).chain(fading)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_label_is_solid_until_its_last_14px_and_fades_out_over_them() {
        let laid: Vec<_> = bands(114.0).collect();
        let ends: Vec<f32> = laid.iter().map(|(band, _)| band.end()).collect();
        let starts: Vec<f32> = laid.iter().skip(1).map(|(band, _)| band.x).collect();
        assert_eq!(starts, ends[..ends.len() - 1], "no gap between bands");
        assert_eq!(laid[0].0.width, 100.0, "solid up to the fade");
        assert_eq!(ends.last(), Some(&114.0), "up to the end");
        let alphas: Vec<f32> = laid.iter().map(|(_, alpha)| *alpha).collect();
        assert!(
            alphas.windows(2).all(|pair| pair[0] > pair[1]),
            "{alphas:?}"
        );
        assert!(alphas.last().is_some_and(|last| *last < 0.1), "{alphas:?}");
    }
}
