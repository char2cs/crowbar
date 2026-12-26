use gpui::{App, InteractiveElement as _, IntoElement, Styled as _, Window, div, px};
use settings::Page;
use ui::{Surface, Theme};

use crate::frame::Frame;
use crate::screen::pages::records::extension_state::{awaiting_review, extension_of};

const SIZE: f32 = 7.0;
const INSET: f32 = 5.0;

pub(super) fn review_dot(
    frame: &Frame<'_>,
    page: &Page,
    window: &Window,
    cx: &App,
) -> Option<impl IntoElement + use<>> {
    let extension = extension_of(page.id().as_str())?;
    awaiting_review(frame.records, extension).then(|| {
        let selector = format!("rail-dot-{}", page.id());
        div()
            .debug_selector(move || selector)
            .absolute()
            .top(px(INSET))
            .right(px(INSET))
            .size(px(SIZE))
            .rounded_full()
            .bg(Theme::of(window, cx).palette(Surface::Window).info())
    })
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Record, RecordAction, RecordFlag};

    use crate::screen::pages::records::test_support::open_extensions;

    #[gpui::test]
    fn only_the_extension_awaiting_review_has_a_dot_on_its_rail_entry(cx: &mut TestAppContext) {
        let git = Record::new("git", "Git").flag(RecordFlag::new("enabled", "On").on());
        let workflows = Record::new("dw", "Workflows")
            .action(RecordAction::new("review", "eye", "Review").labelled("Review"));
        let (_view, cx) = open_extensions(cx, "extensions", vec![git, workflows]);
        assert!(cx.debug_bounds("rail-dot-extension-dw").is_some());
        assert!(cx.debug_bounds("rail-dot-extension-git").is_none());
        assert!(cx.debug_bounds("rail-dot-extensions").is_none());
    }
}
