use std::time::Instant;

use gpui::{Bounds, Pixels, Window};
use gradient::{Conditions, SpaceTheme};
use ui::Motion;

use crate::shell::window::backdrop::grain::Grain;
use crate::shell::window::backdrop::wash::Wash;

#[derive(Default)]
pub(super) struct Layer {
    pub(super) wash: Wash,
    pub(super) grain: Grain,
}

impl Layer {
    pub(super) fn show(
        &mut self,
        (theme, conditions): (&SpaceTheme, Conditions),
        clock: (Instant, Motion),
    ) -> bool {
        let washed = self.wash.show(theme, conditions);
        let grained = self.grain.show(theme.texture(), clock);
        washed || grained
    }

    pub(super) fn snap(
        &mut self,
        (theme, conditions): (&SpaceTheme, Conditions),
    ) -> bool {
        let washed = self.wash.show(theme, conditions);
        let grained = self.grain.snap(theme.texture());
        washed || grained
    }

    pub(super) fn paint_base(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        self.wash.paint_base(bounds, window);
    }

    pub(super) fn paint_fill(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        self.wash.paint_fill(bounds, window);
    }

    pub(super) fn paint_grain(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        self.grain.paint(bounds, window);
    }
}

#[cfg(test)]
mod tests {
    use gradient::{Backing, Scheme};

    use super::*;

    #[test]
    fn snapping_a_texture_in_starts_no_glide() {
        let conditions = Conditions::new(Scheme::Light, Backing::Opaque);
        let (start, motion) = (Instant::now(), Motion::default());
        let mut layer = Layer::default();
        let plain = SpaceTheme::default();
        let mut grainy = SpaceTheme::default();
        grainy.texture_mut().turn_to(1.0, 0.0);
        assert!(layer.snap((&plain, conditions)), "a first look");
        assert!(!layer.snap((&plain, conditions)), "the same");
        assert!(layer.snap((&grainy, conditions)), "textured");
        assert!(!layer.grain.is_gliding(start, motion), "at once");
    }
}
