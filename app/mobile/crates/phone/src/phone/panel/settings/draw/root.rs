use settings::{Block, HOST_RECORDS, Records};
use sheet::{Control, Icon, Page, Row, Section, Tone};
use ui::IconName;

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece::{self, glyph};
use crate::phone::panel::settings::draw::{mode, record};
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;
use crate::phone::panel::settings::settings_event::SettingsEvent;

const ROOT: &str = "settings";
const TITLE: &str = "Settings";
const OPEN: &str = "open";
const HOST: &str = "root:host";
const THEME: &str = "root:theme";

pub(super) fn page(drawing: &mut Drawing<'_>) -> Page {
    let hosts = hosts(drawing);
    let look = section(("root:look", "Appearance"), vec![mode::row(drawing)]);
    let sections = hosts.into_iter().chain([look, app(drawing)]);
    Page {
        id: ROOT.to_owned(),
        title: TITLE.to_owned(),
        detail: None,
        sections: sections.collect(),
        buttons: Vec::new(),
    }
}

fn section(
    (id, title): (&str, &str),
    rows: Vec<Row>,
) -> Section {
    Section {
        title: Some(title.to_owned()),
        ..piece::section(id, rows)
    }
}

fn lists_hosts(page: &settings::Page) -> bool {
    let mut blocks = page.blocks().iter();
    blocks.any(|block| matches!(block, Block::List(list) if list.source() == HOST_RECORDS))
}

fn hosts(drawing: &mut Drawing<'_>) -> Option<Section> {
    let pages = drawing.state.visible_pages();
    let page = pages.into_iter().find(|page| lists_hosts(page))?;
    let place = Deed::Go(Place::Page(page.id().clone()));
    let id = drawing.offer((HOST, OPEN), place);
    let listed = listed_hosts(drawing);
    let text = (listed.len() > 1).then(|| format!("{} hosts", listed.len()));
    let shown = drawing.opening.host.as_deref();
    let current = listed.iter().find(|host| Some(host.id()) == shown);
    let told = current.map(record::words);
    let (detail, tone) = told.unwrap_or((None, Tone::Neutral));
    let title = current.map(settings::Record::title);
    let row = Row {
        detail,
        icon: current.and_then(|host| record::icon(drawing, host)),
        tone,
        controls: vec![Control::Open { id, text }],
        ..piece::row(HOST, title.unwrap_or(page.label()))
    };
    Some(section(("root:hosts", page.label()), vec![row]))
}

fn listed_hosts(drawing: &Drawing<'_>) -> Vec<settings::Record> {
    match drawing.source.records.records(HOST_RECORDS) {
        Records::Ready(hosts) => hosts,
        Records::Loading | Records::Failed => Vec::new(),
    }
}

fn app(drawing: &mut Drawing<'_>) -> Section {
    let theme = theme(drawing);
    let state = drawing.state;
    let pages = state.visible_pages().into_iter();
    let pages = pages.filter(|page| !lists_hosts(page) && page.id().extension().is_none());
    let pages = pages.map(|page| opening(drawing, page));
    let rows = theme.into_iter().chain(pages).collect();
    section(("root:app", "App"), rows)
}

fn theme(drawing: &mut Drawing<'_>) -> Option<Row> {
    let space = drawing.opening.space.clone()?;
    let id = drawing.offer((THEME, OPEN), Deed::Leave(SettingsEvent::Theme));
    let text = Some(space).filter(|name| !name.is_empty());
    Some(opening_row(
        (THEME, "Theme"),
        Some(Icon::of(IconName::Palette)),
        Control::Open { id, text },
    ))
}

fn opening(
    drawing: &mut Drawing<'_>,
    page: &settings::Page,
) -> Row {
    let row = format!("root:{}", page.id());
    let deed = Deed::Go(Place::Page(page.id().clone()));
    let id = drawing.offer((&row, OPEN), deed);
    let title = drawing.state.page_label(page);
    opening_row(
        (&row, title),
        glyph(page.icon()),
        Control::Open { id, text: None },
    )
}

fn opening_row(
    (id, title): (&str, &str),
    icon: Option<Icon>,
    control: Control,
) -> Row {
    Row {
        icon,
        controls: vec![control],
        ..piece::row(id, title)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};
    use settings::{Client, Line, Record};

    #[test]
    fn the_first_page_has_the_host_the_look_and_the_pages_a_finger_can_use() {
        let room = Room::open(backend());
        let page = room.page();
        let titled = |section: &Section| section.title.clone().unwrap_or_default();
        let titles: Vec<String> = page.sections.iter().map(titled).collect();
        assert_eq!(titles, ["Hosts", "Appearance", "App"]);
        let rows = room.rows();
        let named: Vec<&str> = rows.iter().map(|row| row.title.as_str()).collect();
        let want = [
            "Studio",
            "",
            "Theme",
            "Agents",
            "Extensions",
            "Terminal",
            "Fonts & display",
            "Editor",
            "Files",
            "Devices",
            "Active sessions",
        ];
        assert_eq!(named, want);
        assert_eq!(rows[0].detail.as_deref(), Some("studio.local:3737"));
    }

    #[test]
    fn the_first_page_says_how_many_hosts_there_are_beyond_the_shown_one() {
        type Case = (&'static [&'static str], Option<&'static str>);
        const CASES: [Case; 3] = [
            (&["studio"], None),
            (&["box", "studio"], Some("2 hosts")),
            (&["box", "studio", "den"], Some("3 hosts")),
        ];
        for (hosts, told) in CASES {
            let named = |id: &&str| Record::new(*id, "Mac").line(Line::plain(*id));
            let named = hosts.iter().map(named).collect();
            let room = Room::open(backend().with_records("hosts", Records::Ready(named)));
            let row = room.row(HOST);
            assert_eq!(row.detail.as_deref(), Some("studio"), "found by its id");
            let found = match &row.controls[..] {
                [Control::Open { text, .. }] => text.as_deref(),
                _ => Some("not a door"),
            };
            assert_eq!(found, told, "{hosts:?}");
        }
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
