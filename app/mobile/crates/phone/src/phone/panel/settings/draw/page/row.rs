use settings::Page;
use sheet::{Row, Section, Tone};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::page::control;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;

const LINE: &str = "\n";
const RESET: &str = "reset";

pub(super) fn section(
    drawing: &mut Drawing<'_>,
    (page, id): (&Page, &str),
    section: &settings::Section,
) -> Option<Section> {
    let state = drawing.state;
    let shown = section.rows().iter().filter(|row| state.row_visible(row));
    let rows: Vec<Row> = shown.map(|row| setting(drawing, page, row)).collect();
    if rows.is_empty() {
        return None;
    }
    let said = section.description().into_iter().chain(section.note());
    let said: Vec<&str> = said.collect();
    Some(Section {
        title: section.show_header().then(|| section.title().to_owned()),
        detail: (!said.is_empty()).then(|| said.join(LINE)),
        ..piece::section(id, rows)
    })
}

pub(in crate::phone::panel::settings) fn id_of(key: &settings::Key) -> String {
    format!("row:{key}")
}

fn setting(
    drawing: &mut Drawing<'_>,
    page: &Page,
    row: &settings::Row,
) -> Row {
    let id = id_of(row.key());
    let (detail, tone) = words(drawing, page, row);
    let controls = control::control(drawing, &id, row);
    let menu = drawing.state.resettable(row).then(|| {
        let deed = Deed::Reset(Box::new(row.clone()));
        drawing.menu_of((&id, RESET, "Reset"), deed)
    });
    drawing.told(Row {
        detail,
        tone,
        controls: controls.into_iter().collect(),
        menu: menu.into_iter().collect(),
        ..piece::row(&id, row.label())
    })
}

fn words(
    drawing: &Drawing<'_>,
    page: &Page,
    row: &settings::Row,
) -> (Option<String>, Tone) {
    let state = drawing.state;
    let unanswered = state.unanswered_line(row);
    let is_wrong = state.issue(row).is_some();
    let tone = match (&unanswered, is_wrong) {
        (Some(_), _) => Tone::Pending,
        (None, true) => Tone::Error,
        (None, false) => Tone::Neutral,
    };
    let description = state.description(row).map(str::to_owned);
    let words = [description, state.storage_line(page, row), unanswered];
    let words: Vec<String> = words.into_iter().flatten().collect();
    ((!words.is_empty()).then(|| words.join(LINE)), tone)
}

#[cfg(test)]
mod tests {
    use sheet::Value;

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn a_changed_row_can_go_back_to_what_it_was() {
        let mut room = Room::open(backend());
        room.press("root:appearance/open");
        let row = "row:uiFontSize";
        assert_eq!(room.row(row).menu, []);
        room.set("row:uiFontSize/value", Value::Number { number: 20.0 });
        let entry = room.row(row).menu[0].entries[0].id.clone();
        let menu = row.to_owned();
        room.panel.hear(&sheet::Answer::PickEntry { menu, entry });
        assert_eq!(room.row(row).menu, []);
    }
}
