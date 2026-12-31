use gpui::{AnyElement, Bounds, Entity, IntoElement as _, Pixels, Styled as _, canvas};
use stage::Page;

use crate::workspace::Workspace;

pub(crate) fn hole(
    workspace: Entity<Workspace>,
    page: Page,
) -> AnyElement {
    let place = move |bounds: Bounds<Pixels>, window: &mut gpui::Window, cx: &mut gpui::App| {
        let seen = bounds.intersect(&window.content_mask().bounds);
        let place = (!seen.is_empty()).then_some((bounds, seen));
        workspace.update(cx, |workspace, cx| workspace.place(page, place, cx));
    };
    canvas(place, |_, (), _, _| {})
        .absolute()
        .inset_0()
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_lies_exactly_where_its_place_is_drawn(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let place = screen.place_of_code();
        let bar = screen.frame_of("new tab");
        assert!((place.width - 402.0).abs() < 0.5, "{place:?}");
        assert!(place.y + place.height <= bar.y, "above the tabs: {place:?}");
    }
}
