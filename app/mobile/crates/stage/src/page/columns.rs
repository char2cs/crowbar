use crate::page::Page;
use crate::page::place::Place;
use crate::page::room::Room;
use crate::page::sides::Sides;

const THREADS_MOST: f32 = 360.0;

pub(crate) fn columns(
    page: Page,
    opened: Page,
    room: Room,
) -> Place {
    let first = first_beside(opened, room.inside());
    let within = between(page, (first, opened), room.inside());
    let Sides { left, right } = room.sides;
    if page < first {
        return within;
    }
    if page > opened {
        return Place::spanning(within.left + left + right, within.width());
    }
    let is_first = f32::from(u8::from(page == first));
    let is_last = f32::from(u8::from(page == opened));
    let sides = Sides {
        left: left * is_first,
        right: right * is_last,
    };
    let from = within.left + left - sides.left;
    let width = within.width() + sides.left + sides.right;
    Place::spanning(from, width).beside(sides)
}

fn between(
    page: Page,
    (first, opened): (Page, Page),
    width: f32,
) -> Place {
    let end_of_those_before = |end: Page| -> f32 {
        Page::ALL
            .into_iter()
            .filter(|before| *before < end)
            .map(|before| column_width(before, opened, width))
            .sum()
    };
    let left = end_of_those_before(page) - end_of_those_before(first);
    Place::spanning(left, column_width(page, opened, width))
}

pub(crate) fn first_beside(
    opened: Page,
    width: f32,
) -> Page {
    let room = width - opened.least_width();
    std::iter::successors(opened.before(), |page| page.before())
        .scan(room, |room, page| {
            *room -= page.least_width();
            (*room >= 0.0).then_some(page)
        })
        .last()
        .unwrap_or(opened)
}

fn column_width(
    page: Page,
    opened: Page,
    width: f32,
) -> f32 {
    let last_seen_with = std::iter::successors(Some(opened.max(page)), |last| last.before())
        .find(|last| first_beside(*last, width) <= page)
        .unwrap_or(page);
    page.least_width() + share_of_spare(page, last_seen_with, width)
}

fn share_of_spare(
    page: Page,
    opened: Page,
    width: f32,
) -> f32 {
    let first = first_beside(opened, width);
    let least: f32 = Page::ALL
        .into_iter()
        .filter(|one| (first..=opened).contains(one))
        .map(Page::least_width)
        .sum();
    let spare = width - least;
    let to_threads = match first {
        Page::Threads => spare.min(THREADS_MOST - Page::Threads.least_width()),
        _ => 0.0,
    };
    match page {
        Page::Threads => to_threads,
        _ if page == opened => spare - to_threads,
        _ => 0.0,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ROUNDING: f32 = 0.001;

    fn seen(
        opened: Page,
        width: f32,
    ) -> Vec<f32> {
        Page::ALL
            .into_iter()
            .map(|page| columns(page, opened, width.into()))
            .filter(|place| place.right > 0.0 && place.left < width)
            .map(Place::width)
            .collect()
    }

    #[test]
    fn what_is_spare_goes_to_threads_up_to_360_and_then_to_the_page_opened_last() {
        use Page::{Code, Files, Thread};
        type Case<'a> = (f32, Page, &'a [f32]);
        let cases: [Case<'_>; 8] = [
            (680.0, Thread, &[300.0, 380.0]),
            (834.0, Thread, &[360.0, 474.0]),
            (834.0, Code, &[380.0, 454.0]),
            (834.0, Files, &[420.0, 414.0]),
            (1210.0, Thread, &[360.0, 850.0]),
            (1210.0, Code, &[360.0, 380.0, 470.0]),
            (1210.0, Files, &[380.0, 420.0, 410.0]),
            (1376.0, Files, &[316.0, 380.0, 420.0, 260.0]),
        ];
        for (width, opened, expected) in cases {
            assert_eq!(seen(opened, width), expected, "{opened:?} at {width}");
        }
    }

    #[test]
    fn pages_out_of_sight_wait_right_beside_the_others() {
        let opened = [Page::Thread, Page::Code, Page::Files];
        let cases = (680..=1376_u16).flat_map(|width| opened.map(|page| (page, width)));
        for (opened, width) in cases {
            let places = Page::ALL.map(|page| columns(page, opened, f32::from(width).into()));
            let touching = places
                .windows(2)
                .all(|pair| (pair[0].right - pair[1].left).abs() < ROUNDING);
            assert!(touching, "{opened:?} at {width}: {places:?}");
        }
    }
}
