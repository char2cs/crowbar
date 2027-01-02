mod dot;
mod markup;
mod playback;
mod spinner_clock;
mod sprite;
mod sprites;

use gpui::{
    App, Bounds, ElementId, Hsla, IntoElement, Pixels, RenderOnce, Styled, TransformationMatrix,
    Window, canvas,
};

use crate::display::loading::flicker_spinner::playback::Playback;
use crate::display::loading::flicker_spinner::sprite::Layer;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::opaque_debug;

#[derive(IntoElement)]
pub struct FlickerSpinner {
    id: ElementId,
    size: Pixels,
    pattern: Option<&'static str>,
}

impl FlickerSpinner {
    pub fn new(id: impl Into<ElementId>) -> Self {
        Self {
            id: id.into(),
            size: spacing::STEP_4,
            pattern: None,
        }
    }

    pub fn patterns() -> impl Iterator<Item = &'static str> {
        sprites::names()
    }

    pub fn pattern_for(key: &str) -> &'static str {
        sprites::name_for(key)
    }

    #[must_use]
    pub fn pattern(
        mut self,
        name: &'static str,
    ) -> Self {
        self.pattern = Some(name);
        self
    }

    #[must_use]
    pub fn size(
        mut self,
        size: Pixels,
    ) -> Self {
        self.size = size;
        self
    }
}

fn paint_layer(
    layer: &Layer,
    placed: (Bounds<Pixels>, Hsla),
    window: &mut Window,
    cx: &mut App,
) {
    let (opacity, dots) = layer;
    let (bounds, color) = placed;
    let upright = TransformationMatrix::unit();
    let key = format!("flicker/{:x}", gpui::hash(dots)).into();
    let data = Some(dots.as_bytes());
    let ink = color.opacity(*opacity);
    if let Err(error) = window.paint_svg(bounds, key, data, upright, ink, cx) {
        tracing::warn!(%error, "a spinner could not be painted");
    }
}

fn paint(
    layers: &[Layer],
    placed: (Bounds<Pixels>, Hsla),
    window: &mut Window,
    cx: &mut App,
) {
    for layer in layers {
        paint_layer(layer, placed, window, cx);
    }
}

impl RenderOnce for FlickerSpinner {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let color = window.text_style().color;
        let pattern = self.pattern;
        let playback = window.use_keyed_state(self.id, cx, move |_, cx| match pattern {
            Some(name) => Playback::named(name, cx),
            None => Playback::start(cx),
        });
        let shown = playback.update(cx, Playback::frame);
        let layers = shown.map(|(sprite, frame)| sprite.layers(frame));
        canvas(
            |_, _, _| (),
            move |bounds, (), window, cx| {
                let layers = layers.unwrap_or_default();
                paint(&layers, (bounds, color), window, cx);
            },
        )
        .size(self.size)
        .flex_none()
    }
}

opaque_debug!(FlickerSpinner);

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{
        Context, DevicePixels, ParentElement, Render, TestAppContext, VisualTestContext, div, px,
    };

    use super::*;
    use crate::foundation::Theme;
    use crate::testing::test_support::probe::{inks_within, measure, open};

    const STEP: Duration = Duration::from_millis(90);
    const JUST_BEFORE: Duration = Duration::from_millis(1);

    struct Host {
        draws: Rc<Cell<usize>>,
    }

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.draws.set(self.draws.get() + 1);
            FlickerSpinner::new("spinner")
        }
    }

    #[gpui::test]
    fn the_spinner_requests_frames_only_at_its_steps(cx: &mut TestAppContext) {
        cx.update(|cx| Theme::default().install(cx));
        let draws = Rc::new(Cell::new(0));
        let counter = Rc::clone(&draws);
        let (_, cx) = cx.add_window_view(|_, _| Host { draws: counter });
        let settled = draws.get();
        cx.executor()
            .advance_clock(STEP.saturating_sub(JUST_BEFORE));
        assert_eq!(draws.get(), settled, "no frame between steps");
        cx.executor().advance_clock(JUST_BEFORE);
        assert_eq!(draws.get(), settled + 1, "one frame at the step");
        cx.executor().advance_clock(STEP * 10);
        assert_eq!(draws.get(), settled + 11, "one frame per step");
    }

    struct Pair {
        draws: Rc<Cell<usize>>,
        second: bool,
    }

    impl Render for Pair {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.draws.set(self.draws.get() + 1);
            let second = self.second.then(|| FlickerSpinner::new("second"));
            div().child(FlickerSpinner::new("first")).children(second)
        }
    }

    #[gpui::test]
    fn spinners_started_apart_step_together_on_one_redraw(cx: &mut TestAppContext) {
        cx.update(|cx| Theme::default().install(cx));
        let draws = Rc::new(Cell::new(0));
        let counter = Rc::clone(&draws);
        let (pair, cx) = cx.add_window_view(|_, _| Pair {
            draws: counter,
            second: false,
        });
        cx.executor().advance_clock(STEP / 2);
        pair.update(cx, |pair, cx| {
            pair.second = true;
            cx.notify();
        });
        cx.run_until_parked();
        let settled = draws.get();
        cx.executor().advance_clock(STEP * 10);
        assert_eq!(draws.get(), settled + 10, "one redraw per tick for both");
    }

    type Sizes = (gpui::Size<DevicePixels>, f32);

    fn painted(cx: &mut VisualTestContext) -> (Vec<Sizes>, usize) {
        cx.update(|window, _| {
            let scene = window.rendered_scene();
            let sprites = scene.monochrome_sprites.iter();
            let sizes = sprites
                .map(|sprite| (sprite.tile.bounds.size, sprite.bounds.size.width.0))
                .collect();
            (sizes, scene.quads.len())
        })
    }

    #[gpui::test]
    fn the_dots_are_masks_at_twice_the_pixels_they_cover(cx: &mut TestAppContext) {
        const CASES: [(f32, f32, i32, f32); 4] = [
            (12.0, 1.0, 24, 12.0),
            (12.0, 2.0, 48, 24.0),
            (16.0, 1.0, 32, 16.0),
            (14.0, 1.5, 42, 21.0),
        ];
        for (side, scale, stored, covered) in CASES {
            let cx = open(cx, move |_, _| FlickerSpinner::new("s").size(px(side)));
            cx.simulate_scale_factor_change(scale);
            cx.run_until_parked();
            let (sizes, quads) = painted(cx);
            let exact = gpui::size(DevicePixels(stored), DevicePixels(stored));
            assert!(!sizes.is_empty(), "{side} at {scale}: dots are painted");
            let aligned = sizes.iter().all(|seen| *seen == (exact, covered));
            assert!(aligned, "{side} at {scale}: {sizes:?}");
            assert_eq!(quads, 0, "no dot is a snapped quad");
        }
    }

    #[gpui::test]
    fn a_spinner_lights_its_dots_in_the_color_of_the_text_it_stands_in(cx: &mut TestAppContext) {
        for ink in [gpui::red(), gpui::blue()] {
            let inks = inks_within(cx, ink, || FlickerSpinner::new("s"));
            assert!(!inks.is_empty(), "dots are painted");
            let as_written = |seen: &Hsla| seen.opacity(0.0) == ink.opacity(0.0);
            assert!(inks.iter().all(as_written), "{inks:?}");
        }
    }

    #[gpui::test]
    fn the_default_size_is_sixteen_pixels(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| FlickerSpinner::new("s"));
        assert_eq!(f32::from(bounds.size.width), 16.0);
        let small = measure(cx, |_, _| FlickerSpinner::new("s").size(px(14.0)));
        assert_eq!(f32::from(small.size.height), 14.0);
    }
}
