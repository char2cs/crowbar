use gpui::{Bounds, Edges, Pixels, px};

pub(super) const CORNERS: f32 = 22.0;
pub(super) const PADDING: f32 = 4.0;

pub(in crate::code_page) fn seen_in(
    bar: Bounds<Pixels>,
    tab: Bounds<Pixels>,
) -> Bounds<Pixels> {
    let room = bar.extend(Edges {
        left: px(-PADDING),
        ..Edges::default()
    });
    let seen = tab.intersect(&room);
    let apart = CORNERS - f32::from(seen.size.width) / 2.0;
    if apart <= 0.0 {
        return seen;
    }
    let less = CORNERS - (CORNERS * CORNERS - apart * apart).max(0.0).sqrt();
    let inner = Edges {
        top: px(-less),
        bottom: px(-less),
        ..Edges::default()
    };
    seen.extend(inner)
}

#[cfg(test)]
mod tests {
    use gpui::{point, size};

    use super::*;
    use crate::code_page::tab_bar::fading;

    const CASES: [(f32, f32, f32); 8] = [
        (4.0, 4.0, 90.0),
        (0.0, 4.0, 86.0),
        (-40.0, 4.0, 46.0),
        (-66.0, 4.0, 20.0),
        (-81.0, 4.0, 5.0),
        (200.0, 200.0, 90.0),
        (260.0, 260.0, 40.0),
        (290.0, 290.0, 10.0),
    ];
    const BAR: (f32, f32) = (300.0, 52.0);

    fn is_inside(
        x: f32,
        y: f32,
    ) -> bool {
        let round = fading::CORNERS;
        let across = (round - x).max(0.0);
        across.hypot(y - round) <= round + 0.01
    }

    #[test]
    fn a_tab_ends_where_its_bar_does_and_stays_within_the_round_end() {
        let bar = Bounds::new(point(px(0.0), px(0.0)), size(px(BAR.0), px(BAR.1)));
        for (at, left, width) in CASES {
            let tab = Bounds::new(point(px(at), px(4.0)), size(px(90.0), px(44.0)));
            let seen = seen_in(bar, tab);
            let (x, y) = (f32::from(seen.left()), f32::from(seen.top()));
            assert_eq!((x, f32::from(seen.size.width)), (left, width), "at {at}");
            let round = CORNERS.min(width / 2.0);
            let arc = round * (1.0 - std::f32::consts::FRAC_1_SQRT_2);
            let ends = [x + arc, x + width - arc].map(|x| is_inside(x, y + arc));
            assert_eq!(ends, [true; 2], "at {at}");
        }
    }
}
