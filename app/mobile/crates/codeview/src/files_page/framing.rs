use std::cell::Cell;
use std::rc::Rc;

use gpui::{AnyElement, App, Bounds, IntoElement as _, Pixels, Styled as _, Window, canvas};
use sidebar::FileKind;

use crate::look::frame::Frames;

pub(super) fn framing(
    (path, kind): (&str, FileKind),
    frames: &Frames,
) -> AnyElement {
    let (path, frames) = (path.to_owned(), Rc::clone(frames));
    canvas(
        move |frame, window, _| {
            let seen = frame.intersect(&window.content_mask().bounds);
            frames.borrow_mut().push((path, kind, seen));
        },
        |_, (), _, _| {},
    )
    .absolute()
    .inset_0()
    .into_any_element()
}

pub(super) fn ending(end: &Rc<Cell<Option<f32>>>) -> AnyElement {
    let end = Rc::clone(end);
    let tell = move |frame: Bounds<Pixels>, _: &mut Window, _: &mut App| {
        end.set(Some(frame.bottom().into()));
    };
    canvas(tell, |_, (), _, _| {})
        .absolute()
        .inset_0()
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn every_drawn_row_has_its_frame(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        for path in ["file src", "file src/lib.rs", "file README.md"] {
            let held = screen.held_in_files(path);
            assert_eq!(held.map(|row| row.id).as_deref(), Some(path));
        }
    }
}
