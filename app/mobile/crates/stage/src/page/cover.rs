use crate::page::Page;
use crate::page::place::Place;

pub(crate) const CODE_LEFT_OVER: f32 = 50.0;
const DRIFT: f32 = 0.3;
const SHADE: f32 = 0.22;

pub(crate) fn cover(
    page: Page,
    opened: Page,
    width: f32,
) -> Place {
    let is_past_the_code = opened == Page::Files;
    match page {
        Page::Files if opened < Page::Code => {
            Place::spanning(width + CODE_LEFT_OVER, width - CODE_LEFT_OVER)
        },
        Page::Files => Place::spanning(CODE_LEFT_OVER, width - CODE_LEFT_OVER),
        Page::Code if is_past_the_code => Place::spanning(CODE_LEFT_OVER - width, width),
        _ => slid(page.stop() - opened.stop(), width),
    }
}

pub(crate) fn slid(
    ahead: f32,
    width: f32,
) -> Place {
    if ahead >= 0.0 {
        return Place::spanning(ahead.min(1.0) * width, width);
    }
    let under = (-ahead).min(1.0);
    Place::spanning(-under * DRIFT * width, width).shaded(under * SHADE)
}

#[cfg(test)]
mod tests {
    use super::*;

    const WIDTH: f32 = 402.0;

    #[test]
    fn one_page_covers_the_other_as_in_the_simulation() {
        let cases = [
            (Page::Threads, Page::Threads, (0.0, 402.0, 0.0)),
            (Page::Thread, Page::Threads, (402.0, 402.0, 0.0)),
            (Page::Threads, Page::Thread, (-120.6, 402.0, 0.22)),
            (Page::Thread, Page::Thread, (0.0, 402.0, 0.0)),
            (Page::Thread, Page::Code, (-120.6, 402.0, 0.22)),
            (Page::Threads, Page::Files, (-120.6, 402.0, 0.22)),
            (Page::Files, Page::Thread, (452.0, 352.0, 0.0)),
            (Page::Files, Page::Code, (50.0, 352.0, 0.0)),
            (Page::Code, Page::Files, (-352.0, 402.0, 0.0)),
            (Page::Files, Page::Files, (50.0, 352.0, 0.0)),
        ];
        for (page, opened, (left, width, shade)) in cases {
            let place = cover(page, opened, WIDTH);
            let expected = Place::spanning(left, width).shaded(shade);
            let apart = place.minus(expected);
            let farthest = apart.left.abs().max(apart.right.abs());
            assert!(farthest < 0.01, "{page:?} with {opened:?}: {place:?}");
            assert_eq!(place.shade, shade, "{page:?} with {opened:?}");
        }
    }
}
