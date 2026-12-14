use gpui::{IntoElement, div};
use ui::{Float, Portal};

pub(crate) fn review_cover() -> impl IntoElement {
    Portal::cover("settings-review-cover", |_, _| div()).float(Float::Modal)
}
