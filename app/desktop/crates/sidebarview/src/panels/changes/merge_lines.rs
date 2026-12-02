use std::collections::BTreeSet;

use gpui::{Div, Entity, InteractiveElement, ParentElement, SharedString, Styled, div, px};
use ui::{Checkbox, Surface};

use crate::sidebar::Sidebar;
use crate::sidebar::{SPACE_MD, SPACE_XS, TEXT_SMALL};

pub(crate) const LINE_HEIGHT: f32 = 16.0;

pub(crate) fn row_pitch() -> f32 {
    LINE_HEIGHT + f32::from(SPACE_XS)
}

pub(crate) fn path_row(
    path: &str,
    skipped: &BTreeSet<String>,
    sidebar: &Entity<Sidebar>,
) -> Div {
    let (target, owner) = (path.to_owned(), sidebar.clone());
    let id = SharedString::from(format!("merge-path-{path}"));
    let checkbox = Checkbox::new(id, !skipped.contains(path))
        .on(Surface::Chrome)
        .on_change(move |_, _, cx| {
            owner.update(cx, |this, cx| this.toggle_path(&target, cx));
        });
    let line = div()
        .flex()
        .items_center()
        .h(px(LINE_HEIGHT))
        .gap(SPACE_MD)
        .text_size(TEXT_SMALL)
        .line_height(px(LINE_HEIGHT))
        .debug_selector(|| format!("merge-path-{path}"))
        .child(checkbox)
        .child(div().truncate().child(path.to_owned()));
    div().w_full().h(px(row_pitch())).child(line)
}

pub(crate) fn note(
    text: String,
    color: gpui::Hsla,
) -> Div {
    div()
        .text_size(TEXT_SMALL)
        .line_height(px(LINE_HEIGHT))
        .text_color(color)
        .child(text)
}

#[cfg(test)]
mod tests {
    use gpui::hsla;

    use super::*;

    #[test]
    fn a_note_is_drawn_in_the_colour_it_was_given() {
        let color = hsla(0.5, 0.5, 0.5, 1.0);
        let mut line = note("careful".to_owned(), color);
        assert_eq!(line.text_style().color, Some(color));
    }
}
