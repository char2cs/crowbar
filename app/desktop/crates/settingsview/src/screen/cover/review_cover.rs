use gpui::{IntoElement, div};
use ui::{Float, Portal};

pub(crate) fn review_cover() -> impl IntoElement {
    Portal::cover("settings-review-cover", |_, _| div()).float(Float::Modal)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn the_cover_takes_no_room_in_the_layout(cx: &mut gpui::TestAppContext) {
        let bounds = measure(cx, |_, _| review_cover());
        assert_eq!(f32::from(bounds.size.width), 0.0);
        assert_eq!(f32::from(bounds.size.height), 0.0);
    }
}
