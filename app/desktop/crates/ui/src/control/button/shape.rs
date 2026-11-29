use gpui::Pixels;

use crate::control::Button;
use crate::control::ButtonSize;
use crate::foundation::tokens::radius;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Shape {
    Sized,
    Pill,
}

impl Shape {
    pub(crate) fn radius(
        self,
        size: ButtonSize,
    ) -> Pixels {
        match self {
            Self::Sized => size.radius(),
            Self::Pill => radius::FULL,
        }
    }
}

impl Button {
    /// Keeps the rounding of its size, as a settings row's button does.
    #[must_use]
    pub fn boxed(mut self) -> Self {
        self.shape = Shape::Sized;
        self
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::control::{Button, ButtonSize, ButtonVariant};
    use crate::foundation::IconName;
    use crate::test_support::probe::open;

    fn corner_and_height(
        cx: &mut TestAppContext,
        button: fn() -> Button,
    ) -> (f32, f32) {
        let cx = open(cx, move |_, _| button());
        let size = cx.debug_bounds("probe").unwrap_or_default().size;
        let radius = cx.update(|window, _| {
            let scale = window.scale_factor();
            let height = f32::from(size.height) * scale;
            let quads = window.rendered_scene().quads.iter();
            let sized = quads.filter(|q| (q.bounds.size.height.as_f32() - height).abs() < 1.0);
            let radii = sized.map(|q| q.corner_radii.top_left.as_f32() / scale);
            radii.fold(0.0, f32::max)
        });
        (radius, f32::from(size.height))
    }

    #[gpui::test]
    fn a_labelled_button_is_fully_rounded(cx: &mut TestAppContext) {
        let (radius, height) = corner_and_height(cx, || Button::new("go", "Go"));
        assert_eq!(radius, height / 2.0);
    }

    #[gpui::test]
    fn a_boxed_button_keeps_the_rounding_of_its_size(cx: &mut TestAppContext) {
        let (radius, _) = corner_and_height(cx, || Button::new("go", "Go").boxed());
        assert_eq!(radius, f32::from(ButtonSize::default().radius()));
    }

    #[gpui::test]
    fn an_icon_button_keeps_the_rounding_of_its_size(cx: &mut TestAppContext) {
        let (radius, _) = corner_and_height(cx, || {
            Button::icon_only("go", IconName::Plus).variant(ButtonVariant::Outline)
        });
        assert_eq!(radius, f32::from(ButtonSize::default().radius()));
    }
}
