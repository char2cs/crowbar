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
    #[must_use]
    pub fn pill(mut self) -> Self {
        self.shape = Shape::Pill;
        self
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::control::Button;
    use crate::test_support::probe::open;

    #[gpui::test]
    fn a_pill_button_is_fully_rounded(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| Button::new("go", "Go").pill());
        let size = cx.debug_bounds("probe").unwrap_or_default().size;
        let radius = cx.update(|window, _| {
            let scale = window.scale_factor();
            let height = f32::from(size.height) * scale;
            let quads = window.rendered_scene().quads.iter();
            let sized = quads.filter(|q| (q.bounds.size.height.as_f32() - height).abs() < 1.0);
            let radii = sized.map(|q| q.corner_radii.top_left.as_f32() / scale);
            radii.fold(0.0, f32::max)
        });
        assert_eq!(radius, f32::from(size.height) / 2.0);
    }
}
