use gpui::{AnyElement, Div, IntoElement, ParentElement, Styled, div, px};

use crate::look::Look;
use crate::look::along::along;
use crate::look::face::fit::SHELL_GAP;

pub(in crate::look::face) struct Below {
    pub(in crate::look::face) text: f32,
    pub(in crate::look::face) line: f32,
    pub(in crate::look::face) rows: Vec<usize>,
    pub(in crate::look::face) is_shared: bool,
}

impl Below {
    pub(in crate::look::face) fn drawn(
        &self,
        look: &Look,
        detail: Option<Div>,
        marks: Vec<AnyElement>,
    ) -> Vec<AnyElement> {
        let row = || {
            div()
                .flex()
                .items_center()
                .gap(px(SHELL_GAP))
                .h(look.points(self.line))
        };
        if self.is_shared {
            let shared = div().flex_1().min_w_0().children(detail);
            let shared = row().children(marks).child(shared);
            return vec![shared.into_any_element()];
        }
        let mut marks = marks.into_iter();
        let rows = self.rows.iter();
        let rows = rows.map(|count| row().children(marks.by_ref().take(*count)));
        let detail = detail.map(IntoElement::into_any_element).into_iter();
        detail
            .chain(rows.map(IntoElement::into_any_element))
            .collect()
    }

    pub(in crate::look::face) fn height(&self) -> f32 {
        let marks = self.line * along(self.rows.len());
        if self.is_shared {
            return self.text.max(marks);
        }
        self.text + marks
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn marks_beside_the_detail_take_no_height_of_their_own() {
        let below = |rows: &[usize], is_shared| Below {
            text: 36.0,
            line: 25.0,
            rows: rows.to_vec(),
            is_shared,
        };
        assert!((below(&[1], true).height() - 36.0).abs() < 0.01);
        assert!((below(&[2, 1], false).height() - 86.0).abs() < 0.01);
    }
}
