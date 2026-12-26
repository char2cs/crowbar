use std::cell::RefCell;
use std::rc::Rc;

use gpui::{App, Entity, IntoElement as _, Pixels};
use gpui_kit::base::input::{EditorScrollbarContext, EditorScrollbarRenderer};
use gpui_kit::base::{Scrollbar, ScrollbarAxis, ScrollbarHandle as _};
use gpui_kit::component::input::EditorState;
use layout::{Reach, ScrollFacts};

#[derive(Clone, Default)]
pub(crate) struct PresentedScroll(Rc<RefCell<Option<EditorScrollbarContext>>>);

impl PresentedScroll {
    pub(crate) fn of(
        state: &Entity<EditorState>,
        cx: &mut App,
    ) -> Self {
        let scrolled = Self::default();
        let renderer = scrolled.renderer();
        state.update(cx, |state, _| state.set_scrollbar_renderer(Some(renderer)));
        scrolled
    }

    fn renderer(&self) -> EditorScrollbarRenderer {
        let seen = self.clone();
        Rc::new(move |context, _, _| {
            seen.0.replace(Some(context.clone()));
            Scrollbar::new(&context)
                .axis(context.axis())
                .placement(context.placement())
                .into_any_element()
        })
    }

    pub(crate) fn facts(
        &self,
        width: Pixels,
    ) -> ScrollFacts {
        let seen = self.0.borrow();
        let Some(seen) = seen.as_ref() else {
            return ScrollFacts::STILL;
        };
        let (offset, content) = (seen.offset(), seen.content_size());
        let height = seen.viewport_bounds().size.height;
        let wrapped = seen.axis() == ScrollbarAxis::Vertical;
        let across = Some(reach(-offset.x, content.width - width));
        ScrollFacts {
            handle: false,
            x: across.filter(|_| !wrapped).unwrap_or(Reach::Fixed),
            y: reach(-offset.y, content.height - height),
        }
    }
}

fn reach(
    scrolled: Pixels,
    range: Pixels,
) -> Reach {
    Reach::of(f32::from(scrolled), f32::from(range))
}

#[cfg(test)]
mod tests {
    use gpui::{Point, ScrollDelta, ScrollEvent, TestAppContext, VisualTestContext, point, px};

    use super::*;
    use crate::Access;
    use crate::EditorView;
    use crate::view::editor_view::test_support::opened;

    const FIXED: Reach = Reach::Fixed;
    const AT_START: Reach = Reach::Scrolls {
        back: false,
        ahead: true,
    };
    const AT_END: Reach = Reach::Scrolls {
        back: true,
        ahead: false,
    };

    fn wheeled_to_the_end(window: &mut VisualTestContext) {
        let at = window
            .debug_bounds("editor-body")
            .expect("an editor")
            .center();
        let far = point(px(-100_000.0), px(-100_000.0));
        for delta in [point(far.x, px(0.0)), point(px(0.0), far.y)] {
            window.simulate_event(wheel(at, delta));
            window.run_until_parked();
        }
    }

    fn wheel(
        position: Point<Pixels>,
        delta: Point<Pixels>,
    ) -> ScrollEvent {
        ScrollEvent {
            position,
            delta: ScrollDelta::Pixels(delta),
            ..ScrollEvent::default()
        }
    }

    fn reaches(
        view: &Entity<EditorView>,
        window: &mut VisualTestContext,
    ) -> (Reach, Reach) {
        let facts = view.read_with(window, EditorView::scroll_facts);
        assert!(!facts.handle);
        (facts.x, facts.y)
    }

    #[gpui::test]
    fn a_file_that_fits_has_nothing_to_scroll(cx: &mut TestAppContext) {
        let (view, window) = opened(("a\nb", None), Access::Editable, cx);
        window.run_until_parked();
        assert_eq!(reaches(&view, window), (FIXED, FIXED));
    }

    #[gpui::test]
    fn long_lines_and_many_rows_say_which_way_they_can_still_move(cx: &mut TestAppContext) {
        let text = format!("{}\n{}", "wide ".repeat(2_000), "row\n".repeat(500));
        let (view, window) = opened((&text, None), Access::Editable, cx);
        window.run_until_parked();
        assert_eq!(reaches(&view, window), (AT_START, AT_START));
        wheeled_to_the_end(window);
        assert_eq!(reaches(&view, window), (AT_END, AT_END));
    }
}
