use gpui::{App, Div, IntoElement, Pixels, RenderOnce, Styled, Window, div, px};

use crate::control::divider::axis::Axis;
use crate::foundation::Surface;
use crate::foundation::Theme;

#[derive(Debug, Clone, Copy, IntoElement)]
pub struct Separator {
    axis: Axis,
    surface: Surface,
}

impl Separator {
    pub fn horizontal() -> Self {
        Self {
            axis: Axis::Horizontal,
            surface: Surface::default(),
        }
    }

    pub fn vertical() -> Self {
        Self {
            axis: Axis::Vertical,
            surface: Surface::default(),
        }
    }

    #[must_use]
    pub fn on(
        mut self,
        surface: Surface,
    ) -> Self {
        self.surface = surface;
        self
    }
}

const THICKNESS: Pixels = px(1.0);

impl RenderOnce for Separator {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let color = Theme::of(window, cx).palette(self.surface).border();
        let line: Div = div().flex_none().bg(color);
        match self.axis {
            Axis::Horizontal => line.h(THICKNESS).w_full(),
            Axis::Vertical => line.w(THICKNESS).h_full(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{ParentElement, Styled, TestAppContext, div, px};

    use super::*;
    use crate::testing::test_support::probe::measure;

    #[gpui::test]
    fn lines_are_one_pixel_thick(cx: &mut TestAppContext) {
        let horizontal = measure(cx, |_, _| Separator::horizontal());
        assert_eq!(f32::from(horizontal.size.height), 1.0);
        let vertical = measure(cx, |_, _| div().h(px(20.0)).child(Separator::vertical()));
        assert_eq!(f32::from(vertical.size.width), 1.0);
    }
}
