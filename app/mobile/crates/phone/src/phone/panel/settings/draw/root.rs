use settings::PageGroup;
use sheet::{Control, Page, Row, Section};

use crate::phone::panel::piece::{self, glyph};
use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::engine;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;

const ROOT: &str = "settings";
const TITLE: &str = "Settings";
const OPEN: &str = "open";

pub(super) fn page(drawing: &mut Drawing<'_>) -> Page {
    let pages = drawing.state.visible_pages();
    let groups = pages.chunk_by(|one, next| one.group() == next.group());
    Page {
        id: ROOT.to_owned(),
        title: TITLE.to_owned(),
        detail: None,
        sections: groups.filter_map(|pages| section(drawing, pages)).collect(),
        buttons: Vec::new(),
    }
}

fn section(
    drawing: &mut Drawing<'_>,
    pages: &[&settings::Page],
) -> Option<Section> {
    let group = pages.first()?.group();
    let (id, title) = (id_of(group), group.label().to_owned());
    let is_engine = group == PageGroup::Engine;
    let chooser = is_engine.then(|| engine::chooser(drawing)).flatten();
    let is_far = group != PageGroup::Client;
    Some(Section {
        title: Some(title),
        detail: is_far.then(|| engine::away(drawing)).flatten(),
        chooser,
        ..piece::section(
            id,
            pages.iter().map(|page| opening(drawing, page)).collect(),
        )
    })
}

fn id_of(group: PageGroup) -> &'static str {
    match group {
        PageGroup::Client => "root:client",
        PageGroup::Engine => "root:engine",
        PageGroup::Extensions => "root:extensions",
    }
}

fn opening(
    drawing: &mut Drawing<'_>,
    page: &settings::Page,
) -> Row {
    let row = format!("root:{}", page.id());
    let deed = Deed::Go(Place::Page(page.id().clone()));
    let id = drawing.offer((&row, OPEN), deed);
    Row {
        icon: glyph(page.icon()),
        controls: vec![Control::Open { id }],
        ..piece::row(&row, drawing.state.page_label(page))
    }
}

#[cfg(test)]
mod tests {
    use settings::Client;

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    type Group = (String, Vec<String>);

    fn told(section: Section) -> Group {
        let rows = section.rows.into_iter().map(|row| row.title).collect();
        (section.title.unwrap_or_default(), rows)
    }

    #[test]
    fn the_first_page_has_the_groups_of_the_desktop_with_what_a_finger_can_use() {
        const GROUPS: [(&str, &[&str]); 3] = [
            (
                "Client",
                &["Terminal", "Fonts & display", "Editor", "Files"],
            ),
            ("Engine", &["Agents", "Devices", "Active sessions"]),
            ("Extensions", &["All extensions", "Notes", "Git", "Flows"]),
        ];
        let sections = Room::open(backend()).page().sections.into_iter();
        let found: Vec<Group> = sections.map(told).collect();
        let named = |rows: &[&str]| rows.iter().map(|row| (*row).to_owned()).collect();
        let want = GROUPS.map(|(title, rows)| (title.to_owned(), named(rows)));
        assert_eq!(found, want);
    }

    #[test]
    fn the_keys_have_a_page_where_there_is_a_keyboard() {
        let shortcuts = vec!["agent.newChat".to_owned()];
        let cases = [(vec![], false), (shortcuts, true)];
        for (shortcuts, has_page) in cases {
            let room = Room::open_on(Client::Touch { shortcuts }, backend());
            let mut rows = room.rows().into_iter();
            assert_eq!(rows.any(|row| row.id == "root:keybindings"), has_page);
        }
    }
}
