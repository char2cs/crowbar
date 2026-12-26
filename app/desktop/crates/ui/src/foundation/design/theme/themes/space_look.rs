use crate::foundation::design::theme::tint::space_tint::SpaceTint;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct SpaceLook {
    pub(crate) tint: SpaceTint,
    pub(crate) crossfade: Option<(SpaceTint, f32)>,
}

impl SpaceLook {
    #[must_use]
    pub fn new(tint: SpaceTint) -> Self {
        Self {
            tint,
            crossfade: None,
        }
    }

    #[must_use]
    pub fn crossfading_from(
        self,
        tint: SpaceTint,
        progress: f32,
    ) -> Self {
        Self {
            crossfade: Some((tint, progress)),
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::rgb;

    use super::*;
    use crate::foundation::{Appearance, Surface, Theme};

    #[test]
    fn a_crossfading_look_starts_on_the_tint_it_leaves_and_lands_on_its_own() {
        let leaving = SpaceTint::of(rgb(0x0033_6699), Appearance::Dark);
        let worn = SpaceLook::new(SpaceTint::of(rgb(0x0099_3333), Appearance::Dark));
        let primary = |look| {
            Theme::default()
                .wearing(look)
                .palette(Surface::Window)
                .primary()
        };
        let fading = |progress| primary(worn.crossfading_from(leaving, progress));
        assert_eq!(fading(0.0), primary(SpaceLook::new(leaving)));
        assert_eq!(fading(1.0), primary(worn));
    }
}
