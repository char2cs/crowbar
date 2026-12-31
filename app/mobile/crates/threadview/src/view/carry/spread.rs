use std::ops::Range;

use sidebar::RowId;
use ui::Extents;

use crate::page::Page;
use crate::page::line::Line;
use crate::page::place::Place;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;
use crate::view::carry::slot::Slot;

pub(crate) struct Spread {
    slots: Vec<(Slot, f32)>,
}

impl Spread {
    pub(crate) fn of<'a>(
        (page, place): (&Page, &Place),
        parting: &Parting,
        openings: impl IntoIterator<Item = (&'a Room, f32)>,
    ) -> Self {
        let (row, height) = (&parting.row, parting.height);
        let held = held(page, row);
        let opened = openings.into_iter().filter_map(|(room, share)| {
            let at = position((page, place), row, room)?;
            (share > 0.0).then_some((at, room, share))
        });
        let tall = |line| Some((line, *page.heights.get(line)?));
        let rows: Vec<(usize, f32)> = held.clone().filter_map(tall).collect();
        let filled = opened.flat_map(|(at, room, share)| {
            let returns = *room == Room::Home && parting.returns.is_some();
            let lines = rows.iter().filter(move |_| returns);
            let coming = lines.map(move |line| (at, Slot::Coming(line.0), line.1 * share));
            let gap = (!returns).then_some((at, Slot::Gap, height * share));
            coming.chain(gap)
        });
        let filled: Vec<(usize, Slot, f32)> = filled.collect();
        let slots = (0..=page.lines.len()).flat_map(|at| {
            let here = filled.iter().filter(move |one| one.0 == at);
            let opened = here.map(|one| (one.1, one.2));
            let tall = page.heights.get(at).copied();
            let line = tall.filter(|_| !held.contains(&at));
            opened.chain(line.map(|tall| (Slot::Line(at), tall)))
        });
        Self {
            slots: slots.collect(),
        }
    }

    pub(crate) fn slot(
        &self,
        at: usize,
    ) -> Option<(Slot, f32)> {
        self.slots.get(at).copied()
    }

    pub(crate) fn count(&self) -> usize {
        self.slots.len()
    }

    pub(crate) fn extents(&self) -> Extents {
        let ends = self.slots.iter().scan(0.0, |end, slot| {
            *end += slot.1;
            Some(*end)
        });
        Extents::Stacked(std::iter::once(0.0).chain(ends).collect::<Vec<_>>().into())
    }

    pub(crate) fn under(
        &self,
        y: f32,
    ) -> Option<(Slot, f32, f32)> {
        let mut top = 0.0;
        self.slots.iter().find_map(|(slot, height)| {
            let found = (y < top + height).then_some((*slot, top, *height));
            top += height;
            found
        })
    }
}

pub(crate) fn held(
    page: &Page,
    row: &RowId,
) -> Range<usize> {
    let beneath = under_row(page, row);
    let Some(start) = line_of(page, row) else {
        return 0..0;
    };
    start..beneath.unwrap_or(start + 1)
}

pub(crate) fn is_old_place(
    (page, place): (&Page, &Place),
    subject: &RowId,
    room: &Room,
) -> bool {
    let (Room::Before(row) | Room::After(row)) = room else {
        return false;
    };
    let lines = held(page, subject);
    let open = position((page, place), subject, room);
    let is_there = open.is_some_and(|open| lines.start <= open && open <= lines.end);
    let depth = |row: &RowId| line_of(page, row).and_then(|at| depth_of(page, at));
    !lines.is_empty() && is_there && depth(row) == depth(subject)
}

fn depth_of(
    page: &Page,
    line: usize,
) -> Option<u8> {
    page.row_of(page.lines.get(line)?).map(|row| row.depth)
}

pub(crate) fn has_room(
    (page, place): (&Page, &Place),
    row: &RowId,
    room: &Room,
) -> bool {
    position((page, place), row, room).is_some()
}

fn position(
    (page, place): (&Page, &Place),
    subject: &RowId,
    room: &Room,
) -> Option<usize> {
    match room {
        Room::Home => line_of(page, subject),
        Room::Before(row) => line_of(page, row),
        Room::After(row) => under_row(page, row),
        Room::Into(row) => {
            let is_this_page = matches!(place, Place::Inside(id) if id == row);
            is_this_page.then_some(page.lines.len())
        },
    }
}

fn line_of(
    page: &Page,
    row: &RowId,
) -> Option<usize> {
    let is_of = |line: &Line| page.row_of(line).is_some_and(|one| &one.id == row);
    page.lines.iter().position(is_of)
}

fn under_row(
    page: &Page,
    row: &RowId,
) -> Option<usize> {
    let start = line_of(page, row)?;
    let depth = page.row_of(page.lines.get(start)?)?.depth;
    let is_beneath = |line: &Line| page.row_of(line).is_some_and(|one| one.depth > depth);
    let beneath = page.lines.iter().skip(start + 1);
    let beneath = beneath.take_while(|line| is_beneath(line)).count();
    Some(start + 1 + beneath)
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use sidebar::{ProjectTree, RemovalTray};

    use super::*;
    use crate::page::outline::Outline;
    use crate::test_support::rows::home;

    const TALL: f32 = 10.0;

    fn page(place: &Place) -> Page {
        let tree = ProjectTree {
            rows: home(),
            ..ProjectTree::default()
        };
        let tray = RemovalTray::default();
        let lines = Outline::lines(&tree.rows, place, &tray);
        let heights = vec![TALL; lines.len()];
        Page::new(Rc::new(tree), (lines, heights), (1.0, 402.0))
    }

    fn parting(subject: &str) -> Parting {
        Parting::new("home".into(), subject.into(), (TALL, TALL))
    }

    fn drawn(
        place: &Place,
        subject: &str,
        room: &Room,
    ) -> Vec<String> {
        let page = page(place);
        let spread = Spread::of((&page, place), &parting(subject), [(room, 1.0)]);
        let name = |slot: usize| {
            let line = page.lines.get(slot)?;
            Some(page.row_of(line)?.id.as_str().to_owned())
        };
        let told = |(slot, _): &(Slot, f32)| match slot {
            Slot::Gap => "_".to_owned(),
            Slot::Coming(at) => format!("+{}", name(*at).unwrap_or_default()),
            Slot::Line(at) => name(*at).unwrap_or_else(|| "-".to_owned()),
        };
        spread.slots.iter().map(told).collect()
    }

    type Case = (&'static str, Room, &'static str);

    fn shows(
        place: &Place,
        cases: &[Case],
    ) {
        for (subject, room, wanted) in cases {
            let shown = drawn(place, subject, room).join(" ");
            assert_eq!(&shown, wanted, "{subject} {room:?} on {place:?}");
        }
    }

    #[test]
    fn the_carried_row_leaves_its_place_and_a_gap_opens_where_it_will_land() {
        let id = |id: &str| RowId::from(id);
        let cases: [Case; 5] = [
            ("locks", Room::Home, "crowbar ideas _"),
            ("locks", Room::Before(id("ideas")), "crowbar _ ideas"),
            ("locks", Room::After(id("crowbar")), "crowbar _ ideas"),
            ("locks", Room::Into(id("ideas")), "crowbar ideas"),
            ("locks", Room::Before(id("game")), "crowbar ideas"),
        ];
        shows(&Place::Home, &cases);
    }

    #[test]
    fn a_page_has_a_gap_at_its_end_and_above_its_first_row() {
        let id = |id: &str| RowId::from(id);
        let ideas = [("locks", Room::Into(id("ideas")), "game map _")];
        shows(&Place::Inside(id("ideas")), &ideas);
        let branches = [
            ("drafts", Room::Home, "main _ later release notes old -"),
            (
                "notes",
                Room::Into(id("main")),
                "main drafts stops later release old -",
            ),
        ];
        shows(&Place::Inside(id("crowbar")), &branches);
    }

    #[test]
    fn the_places_right_beside_the_carried_row_are_its_old_one() {
        let place = Place::Home;
        let page = page(&place);
        let id = |id: &str| RowId::from(id);
        let cases = [
            ("ideas", Room::Before(id("locks")), true),
            ("ideas", Room::After(id("crowbar")), true),
            ("ideas", Room::Before(id("crowbar")), false),
            ("crowbar", Room::Before(id("ideas")), true),
            ("crowbar", Room::After(id("ideas")), false),
            ("locks", Room::Into(id("ideas")), false),
        ];
        for (subject, room, wanted) in cases {
            let is_old = is_old_place((&page, &place), &id(subject), &room);
            assert_eq!(is_old, wanted, "{subject} {room:?}");
        }
    }

    #[test]
    fn only_a_returning_row_fills_the_place_that_opens_for_it() {
        let place = Place::Home;
        let page = page(&place);
        let cases = [(None, "_"), (Some(("Move".into(), "No".into())), "+2")];
        for (returns, wanted) in cases {
            let mut parting = parting("locks");
            parting.returns = returns;
            let spread = Spread::of((&page, &place), &parting, [(&Room::Home, 0.5)]);
            let opened = spread.slots.iter().filter_map(|(slot, height)| match slot {
                Slot::Line(_) => None,
                Slot::Gap => Some(("_".to_owned(), *height)),
                Slot::Coming(at) => Some((format!("+{at}"), *height)),
            });
            let opened: Vec<_> = opened.collect();
            assert_eq!(opened, [(wanted.to_owned(), TALL * 0.5)]);
        }
    }

    #[test]
    fn a_height_is_found_again_in_the_line_or_the_gap_under_it() {
        let place = Place::Home;
        let page = page(&place);
        let row = RowId::from("locks");
        let room = Room::Before(RowId::from("ideas"));
        let spread = Spread::of((&page, &place), &parting("locks"), [(&room, 0.5)]);
        let cases = [
            (0.0, Some((Slot::Line(0), 0.0, TALL))),
            (12.0, Some((Slot::Gap, TALL, 5.0))),
            (16.0, Some((Slot::Line(1), 15.0, TALL))),
            (25.0, None),
        ];
        for (y, wanted) in cases {
            assert_eq!(spread.under(y), wanted, "{y}");
        }
        assert_eq!((spread.count(), spread.extents().height()), (3, 25.0));
        assert_eq!(held(&page, &row), 2..3);
    }
}
