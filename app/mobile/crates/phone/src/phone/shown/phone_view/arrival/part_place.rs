use gpui::{Bounds, Context, Pixels, Size, Window, point};
use sheet::Frame;
use ui::Readout;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::elements::frame;

const HALF: f32 = 0.5;

impl PhoneView {
    pub(super) fn with_place_of(
        id: String,
        window: &Window,
        cx: &mut Context<'_, Self>,
        then: impl FnOnce(&mut Self, Frame, &Window, &mut Context<'_, Self>) + 'static,
    ) {
        let view = cx.weak_entity();
        window.defer(cx, move |window, cx| {
            let parts = Readout::of(window, cx);
            let part = parts.iter().find(|part| part.id == id);
            let place: Bounds<Pixels> = part.map_or_else(|| middle_of(window), |part| part.frame);
            let told = view.update(cx, |view, cx| then(view, frame(place), window, cx));
            told.unwrap_or_default();
        });
    }
}

fn middle_of(window: &Window) -> Bounds<Pixels> {
    let middle = window.viewport_size().map(|side| side * HALF);
    Bounds::new(point(middle.width, middle.height), Size::default())
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{TestAppContext, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    fn telling(
        found: &Rc<Cell<Option<Frame>>>
    ) -> impl FnOnce(&mut PhoneView, Frame, &Window, &mut Context<'_, PhoneView>) + 'static {
        let told = Rc::clone(found);
        move |_, place, _, _| told.set(Some(place))
    }

    #[gpui::test]
    fn a_part_is_found_where_it_stands(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        let wanted = frame(opened.part("host-devbox"));
        let found = Rc::new(Cell::new(None));
        let view = opened.ear.view.clone();
        view.update_in(&mut opened.window, |_, window, cx| {
            let tell = telling(&found);
            PhoneView::with_place_of("host-devbox".to_owned(), window, cx, tell);
        });
        opened.window.run_until_parked();
        assert_eq!(found.get(), Some(wanted));
    }
}
