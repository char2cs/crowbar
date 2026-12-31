pub(super) mod drawing;
mod extra;
pub(super) mod mode;
pub(super) mod page;
pub(super) mod piece;
mod record;
mod root;

use sheet::Page;

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::opened::place::Place;

pub(super) fn pages(
    drawing: &mut Drawing<'_>,
    path: &[Place],
) -> Vec<Page> {
    let first = root::page(drawing);
    let rest = path.iter().filter_map(|place| behind(drawing, place));
    std::iter::once(first).chain(rest).collect()
}

fn behind(
    drawing: &mut Drawing<'_>,
    place: &Place,
) -> Option<Page> {
    match place {
        Place::Page(page) => {
            let page = drawing.state.visible_page(page)?;
            Some(page::page(drawing, page))
        },
        Place::Permissions(extension) => extra::permission::page(drawing, (place, extension)),
        Place::Review { extension, shown } => {
            Some(extra::review::page(drawing, (place, extension), shown))
        },
    }
}

#[cfg(test)]
mod tests {
    use settings::{PageId, Record, Records};

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn the_pages_stand_in_the_order_they_were_opened() {
        let notes = Record::new("notes", "Notes").opening(PageId::of_extension("notes"));
        let backend = backend().with_records("extensions", Records::Ready(vec![notes]));
        let mut room = Room::open(backend);
        room.press("root:extensions/open");
        room.press("extensions:notes/open");
        let pages = room.sheet().pages.into_iter();
        let titles: Vec<String> = pages.map(|page| page.title).collect();
        assert_eq!(titles, ["Settings", "Extensions", "Notes"]);
    }
}
