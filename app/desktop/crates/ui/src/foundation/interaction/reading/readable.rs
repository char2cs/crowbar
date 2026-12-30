use gpui::{App, Bounds, ParentElement, Pixels, SharedString, Styled as _, Window, canvas};

use crate::foundation::interaction::reading::part_role::PartRole;
use crate::foundation::interaction::reading::read_part::ReadPart;
use crate::foundation::interaction::reading::readout::Readout;
use crate::foundation::motion::Pose;

type Named = (SharedString, SharedString, PartRole);

pub trait Readable: ParentElement + Sized {
    #[must_use]
    fn readable(
        self,
        part: Named,
        cx: &App,
    ) -> Self {
        self.readable_as(part, Pose::Off, cx)
    }

    #[must_use]
    fn readable_as(
        self,
        part: Named,
        chosen: Pose,
        cx: &App,
    ) -> Self {
        if !Readout::is_asked(cx) {
            return self;
        }
        let read = move |frame: Bounds<Pixels>, window: &mut Window, cx: &mut App| {
            let seen = frame.intersect(&window.content_mask().bounds);
            Readout::add(read_part(part, chosen, seen), cx);
        };
        let read = canvas(read, |_, (), _, _| {});
        self.child(read.absolute().inset_0())
    }
}

fn read_part(
    part: Named,
    chosen: Pose,
    frame: Bounds<Pixels>,
) -> ReadPart {
    let (id, label, role) = part;
    ReadPart {
        id,
        label,
        role,
        chosen,
        frame,
    }
}

impl<E: ParentElement> Readable for E {}

#[cfg(test)]
mod tests {
    use gpui::{Div, TestAppContext, div, px};

    use super::*;
    use crate::testing::test_support::probe::open;

    fn half_seen(
        below: f32,
        cx: &App,
    ) -> Div {
        let part = ("row".into(), "A row".into(), PartRole::Button);
        let row = div().absolute().top(px(below)).size(px(60.0));
        let row = row.readable_as(part, Pose::On, cx);
        div().relative().size(px(30.0)).overflow_hidden().child(row)
    }

    #[gpui::test]
    fn a_part_is_as_large_as_what_can_be_seen_of_it(cx: &mut TestAppContext) {
        const CASES: [(f32, Option<f32>); 3] =
            [(0.0, Some(30.0)), (20.0, Some(10.0)), (40.0, None)];
        for (below, seen) in CASES {
            let cx = open(cx, move |_, cx| half_seen(below, cx));
            let found = cx.update(Readout::of);
            let heights = found.first().map(|part| f32::from(part.frame.size.height));
            assert_eq!(heights, seen, "{below}");
            assert!(found.iter().all(|part| part.chosen == Pose::On), "{below}");
        }
    }
}
