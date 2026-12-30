use gpui::prelude::FluentBuilder as _;
use gpui::{App, InteractiveElement as _, IntoElement, Styled as _, Window, div, px};
use settings::Page;
use ui::{Surface, Theme};

use crate::frame::Frame;
use crate::screen::pages::records::extension_state::awaiting_review;

const SIZE: f32 = 7.0;
const CORNER: f32 = 5.0;

pub(super) fn review_dot(
    frame: &Frame<'_>,
    page: &Page,
    window: &Window,
    cx: &App,
) -> Option<impl IntoElement + use<>> {
    let extension = page.id().extension()?;
    awaiting_review(frame.records, extension).then(|| {
        let selector = format!("rail-dot-{}", page.id());
        div()
            .debug_selector(move || selector)
            .flex_none()
            .size(px(SIZE))
            .rounded_full()
            .bg(Theme::of(window, cx).palette(Surface::Window).info())
            .when(frame.width.is_narrow(), |dot| {
                dot.absolute().top(px(CORNER)).right(px(CORNER))
            })
    })
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Pixels, TestAppContext, VisualTestContext, px, size};
    use settings::{Record, RecordAction, RecordFlag};

    use crate::screen::pages::records::test_support::open_extensions;

    #[gpui::test]
    fn only_the_extension_awaiting_review_has_a_dot_on_its_rail_entry(cx: &mut TestAppContext) {
        let git = Record::new("git", "Git").flag(RecordFlag::new("enabled", "On").on());
        let needs_review = Record::new("dw", "Workflows")
            .action(RecordAction::new("review", "eye", "Review").labelled("Review"));
        let (_view, cx) = open_extensions(cx, "extensions", vec![git, needs_review]);
        assert!(cx.debug_bounds("rail-dot-extension-dw").is_some());
        assert!(cx.debug_bounds("rail-dot-extension-git").is_none());
        assert!(cx.debug_bounds("rail-dot-extensions").is_none());
    }

    fn dot_in(
        cx: &mut VisualTestContext,
        pane: Pixels,
    ) -> (Bounds<Pixels>, Bounds<Pixels>) {
        cx.simulate_resize(size(pane, px(900.0)));
        cx.run_until_parked();
        let entry = cx.debug_bounds("rail-extension-dw").unwrap();
        (entry, cx.debug_bounds("rail-dot-extension-dw").unwrap())
    }

    #[gpui::test]
    fn the_dot_ends_a_wide_entry_on_its_middle_and_sits_in_the_corner_of_a_narrow_one(
        cx: &mut TestAppContext
    ) {
        let needs_review =
            Record::new("dw", "Workflows").action(RecordAction::text("review", "Review"));
        let (_view, cx) = open_extensions(cx, "extensions", vec![needs_review]);
        let (entry, dot) = dot_in(cx, px(900.0));
        assert_eq!(dot.center().y, entry.center().y, "{dot:?} {entry:?}");
        assert_eq!(entry.right() - dot.right(), px(8.0));
        let label = cx.debug_bounds("rail-label-extension-dw").unwrap();
        assert!(label.right() < dot.left(), "a long name ends before it");
        let (entry, dot) = dot_in(cx, px(500.0));
        assert_eq!(dot.top() - entry.top(), px(5.0));
        assert_eq!(entry.right() - dot.right(), px(5.0));
    }
}
