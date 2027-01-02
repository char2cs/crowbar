use std::ops::Range;

use gpui::{AnyElement, Div, ParentElement, Styled, div, px};
use ui::Extents;

pub(crate) fn rows_within(
    within: Range<f32>,
    (extents, scrolled): (&Extents, f32),
    built: impl Fn(Range<usize>) -> Vec<AnyElement>,
) -> Div {
    let (from, to) = (within.start - scrolled, within.end - scrolled);
    let rows = extents.row_at(from)..extents.count();
    let seen = rows.take_while(|row| extents.top_of(*row) < to);
    let seen = seen.filter(|row| extents.top_of(*row + 1) > from);
    let placed = seen.map(|row| {
        let top = extents.top_of(row) + scrolled;
        let place = div().absolute().left_0().right_0().top(px(top));
        place.children(built(row..row + 1))
    });
    div().relative().size_full().children(placed)
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use super::*;

    #[test]
    fn only_the_rows_that_are_there_are_built() {
        let (pitch, count) = (50.0, 4);
        let extents = Extents::Uniform { pitch, count };
        let cases = [
            ((0.0, 10.0), 0.0, 0..1),
            ((40.0, 60.0), 0.0, 0..2),
            ((40.0, 50.0), -50.0, 1..2),
            ((190.0, 220.0), 0.0, 3..4),
            ((220.0, 240.0), 0.0, 0..0),
        ];
        for ((from, to), scrolled, wanted) in cases {
            let built = RefCell::new(0..0);
            let note = |row: Range<usize>| noted(&built, &row);
            let _rows = rows_within(from..to, (&extents, scrolled), note);
            assert_eq!(built.take(), wanted, "{from}..{to} at {scrolled}");
        }
    }

    fn noted(
        built: &RefCell<Range<usize>>,
        row: &Range<usize>,
    ) -> Vec<AnyElement> {
        let mut built = built.borrow_mut();
        if built.is_empty() {
            built.start = row.start;
        }
        built.end = row.end;
        Vec::new()
    }
}
