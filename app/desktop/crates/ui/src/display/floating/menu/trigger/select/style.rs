use gpui::{Pixels, SharedString, px};

use super::{COMPACT_HEIGHT, Select, SelectLook};

impl Select {
    #[must_use]
    pub fn placeholder(
        mut self,
        placeholder: impl Into<SharedString>,
    ) -> Self {
        self.placeholder = placeholder.into();
        self
    }

    #[must_use]
    pub fn width(
        mut self,
        width: Pixels,
    ) -> Self {
        self.width = width;
        self
    }

    #[must_use]
    pub fn fill(mut self) -> Self {
        self.fills = true;
        self
    }

    #[must_use]
    pub fn shrink(mut self) -> Self {
        self.shrinks = true;
        self
    }

    #[must_use]
    pub fn compact(mut self) -> Self {
        self.height = px(COMPACT_HEIGHT);
        self
    }

    #[must_use]
    pub fn slim(mut self) -> Self {
        self.look = SelectLook::Slim;
        self
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::testing::test_support::probe::measure;

    fn options() -> Vec<SharedString> {
        vec!["System".into(), "Light".into(), "Dark".into()]
    }

    #[gpui::test]
    fn trigger_is_thirty_two_pixels_high_and_as_wide_as_requested(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| {
            Select::new("s", options(), Some(1)).width(px(160.0))
        });
        assert_eq!(
            (f32::from(bounds.size.width), f32::from(bounds.size.height)),
            (160.0, 32.0)
        );
    }

    #[gpui::test]
    fn a_slim_trigger_is_28px_tall_and_at_least_150_wide_on_any_window(cx: &mut TestAppContext) {
        let narrow = measure(cx, |_, _| {
            Select::new("s", vec!["A".into()], Some(0))
                .width(px(112.0))
                .slim()
        });
        assert_eq!(
            (f32::from(narrow.size.width), f32::from(narrow.size.height)),
            (150.0, 28.0)
        );
    }

    #[gpui::test]
    fn compact_triggers_are_28px_tall(cx: &mut TestAppContext) {
        let compact = measure(cx, |_, _| {
            Select::new("s", vec!["A".into()], Some(0)).compact()
        });
        let standard = measure(cx, |_, _| Select::new("s", vec!["A".into()], Some(0)));
        assert_eq!(
            (
                f32::from(compact.size.height),
                f32::from(standard.size.height)
            ),
            (28.0, 32.0)
        );
    }
}
