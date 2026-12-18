use gpui::{
    Bounds, ContentMask, IntoElement, Path, Pixels, Rgba, Styled as _, Window, canvas, point,
};

use crate::knob::opacity_wave::placement::{MIDDLE, Placement};
use crate::knob::opacity_wave::wave_path::{FLAT, SPAN, wave};

pub(super) fn wave_stroke(
    inks: [Rgba; 2],
    progress: Option<f32>,
) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, _: &mut gpui::App| {
        paint_wave(window, bounds, (inks, progress));
    };
    canvas(|_, _, _| (), paint).absolute().inset_0()
}

fn paint_wave(
    window: &mut Window,
    bounds: Bounds<Pixels>,
    look: ([Rgba; 2], Option<f32>),
) {
    let ([strong, faint], progress) = look;
    let placement = Placement::within(bounds);
    let Some(path) = placement.stroke(&wave(progress.unwrap_or(1.0))) else {
        return;
    };
    let Some(reached) = progress.filter(|&shown| shown > FLAT) else {
        return window.paint_path(path, faint);
    };
    let split = placement
        .at([SPAN[0] + reached * (SPAN[1] - SPAN[0]), MIDDLE])
        .x;
    let [before, after] = halves(bounds, split);
    paint_within(window, before, (path.clone(), strong));
    paint_within(window, after, (path, faint));
}

fn halves(
    bounds: Bounds<Pixels>,
    split: Pixels,
) -> [Bounds<Pixels>; 2] {
    let reach = bounds.size;
    let top = bounds.top() - reach.height;
    let bottom = bounds.bottom() + reach.height;
    let before = point(bounds.left() - reach.width, top);
    let after = point(bounds.right() + reach.width, bottom);
    [
        Bounds::from_corners(before, point(split, bottom)),
        Bounds::from_corners(point(split, top), after),
    ]
}

fn paint_within(
    window: &mut Window,
    bounds: Bounds<Pixels>,
    stroke: (Path, Rgba),
) {
    let (path, ink) = stroke;
    window.with_content_mask(Some(ContentMask { bounds }), |window| {
        window.paint_path(path, ink);
    });
}

#[cfg(test)]
mod tests {
    use gpui::{px, size};

    use super::*;

    #[test]
    fn the_two_halves_meet_at_the_split() {
        let bounds = Bounds::new(point(px(10.0), px(20.0)), size(px(250.0), px(55.0)));
        let [before, after] = halves(bounds, px(100.0));
        assert_eq!(before.right(), px(100.0), "before");
        assert_eq!(after.left(), px(100.0), "after");
        assert!(before.left() < bounds.left() && after.right() > bounds.right());
    }
}
