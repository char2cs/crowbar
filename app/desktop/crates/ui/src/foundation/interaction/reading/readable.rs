use gpui::{App, Bounds, ParentElement, Pixels, Styled as _, Window, canvas};

use crate::foundation::interaction::reading::read_part::ReadPart;
use crate::foundation::interaction::reading::readout::Readout;

pub trait Readable: ParentElement + Sized {
    #[must_use]
    fn readable(
        self,
        part: ReadPart,
    ) -> Self {
        let read = move |frame: Bounds<Pixels>, window: &mut Window, cx: &mut App| {
            let seen = frame.intersect(&window.content_mask().bounds);
            Readout::add(part.at(seen), cx);
        };
        let read = canvas(read, |_, (), _, _| {});
        self.child(read.absolute().inset_0())
    }
}

impl<E: ParentElement> Readable for E {}

#[cfg(test)]
mod tests {
    use gpui::{Div, TestAppContext, div, px};

    use super::*;
    use crate::testing::test_support::probe::open;

    fn half_seen(below: f32) -> Div {
        let row = div().absolute().top(px(below)).size(px(60.0));
        let row = row.readable(ReadPart::button("row", "A row"));
        div().relative().size(px(30.0)).overflow_hidden().child(row)
    }

    #[gpui::test]
    fn a_part_is_as_large_as_what_can_be_seen_of_it(cx: &mut TestAppContext) {
        const CASES: [(f32, Option<f32>); 3] =
            [(0.0, Some(30.0)), (20.0, Some(10.0)), (40.0, None)];
        for (below, seen) in CASES {
            let cx = open(cx, move |_, _| half_seen(below));
            let found = cx.update(Readout::of);
            let heights = found.first().map(|part| f32::from(part.frame.size.height));
            assert_eq!(heights, seen, "{below}");
        }
    }
}
