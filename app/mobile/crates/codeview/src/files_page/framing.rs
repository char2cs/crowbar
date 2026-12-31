use std::cell::RefCell;
use std::rc::Rc;

use gpui::{AnyElement, Bounds, IntoElement as _, Pixels, Styled as _, canvas};
use sidebar::FileKind;

pub(super) type Frames = Rc<RefCell<Vec<(String, FileKind, Bounds<Pixels>)>>>;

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
