mod actions;
mod listed;
mod words;

use settings::{Column, ListBlock, Record, Records};
use sheet::{Control, Role, Row, Section, Tone};

pub(super) use crate::phone::panel::settings::draw::record::listed::{listed, switches};
pub(super) use crate::phone::panel::settings::draw::record::words::tone_of;

use crate::phone::panel::piece;
use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::engine;
use crate::phone::panel::settings::opened::deed::Deed;

const RETRY: &str = "retry";

pub(super) fn section(
    drawing: &mut Drawing<'_>,
    list: &ListBlock,
) -> Option<Section> {
    match drawing.source.records.records(list.source()) {
        Records::Loading => loading(drawing, list),
        Records::Failed => failed(drawing, list),
        Records::Ready(records) if records.is_empty() => nothing(drawing, list),
        Records::Ready(records) => Some(table(drawing, list, &records)),
    }
}

fn loading(
    drawing: &Drawing<'_>,
    list: &ListBlock,
) -> Option<Section> {
    let section = said(drawing, (list, list.loading()?));
    Some(Section {
        loading: engine::away(drawing).is_none(),
        ..section
    })
}

fn nothing(
    drawing: &Drawing<'_>,
    list: &ListBlock,
) -> Option<Section> {
    Some(said(drawing, (list, list.empty()?)))
}

fn failed(
    drawing: &mut Drawing<'_>,
    list: &ListBlock,
) -> Option<Section> {
    let rows = vec![retry(drawing, list)?];
    Some(Section {
        rows,
        ..empty(list)
    })
}

fn empty(list: &ListBlock) -> Section {
    Section {
        title: list.title().map(str::to_owned),
        ..piece::section(list.source(), Vec::new())
    }
}

fn said(
    drawing: &Drawing<'_>,
    (list, text): (&ListBlock, &str),
) -> Section {
    let away = engine::away(drawing);
    Section {
        detail: Some(away.unwrap_or_else(|| text.to_owned())),
        ..empty(list)
    }
}

fn table(
    drawing: &mut Drawing<'_>,
    list: &ListBlock,
    records: &[Record],
) -> Section {
    let columns = list.columns();
    let name = |column: &Column| column.label().to_owned();
    let row = |record| listed(drawing, (list.source(), columns), record);
    Section {
        rows: records.iter().map(row).collect(),
        columns: columns.iter().map(name).collect(),
        movable: records.iter().all(Record::is_movable),
        ..empty(list)
    }
}

fn retry(
    drawing: &mut Drawing<'_>,
    list: &ListBlock,
) -> Option<Row> {
    let source = list.source();
    let id = format!("{source}:failed");
    let retry = drawing.offer((&id, RETRY), Deed::Retry(source.to_owned()));
    let button = piece::button((retry, "Retry"), Role::Plain);
    Some(drawing.told(Row {
        tone: Tone::Error,
        controls: vec![Control::Button { button }],
        ..piece::row(&id, list.failed()?)
    }))
}

pub(super) fn banner(
    drawing: &mut Drawing<'_>,
    source: &str,
) -> Option<Section> {
    let Records::Ready(notices) = drawing.source.records.records(source) else {
        return None;
    };
    let notice = notices.first()?;
    let row = listed(drawing, (source, &[]), notice);
    Some(piece::section(source, vec![row]))
}

#[cfg(test)]
mod tests {
    use settings::{RecordCommand, Records};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn a_list_says_that_it_loads_failed_or_is_empty() {
        const CASES: [(Records, bool, usize); 3] = [
            (Records::Loading, true, 0),
            (Records::Failed, false, 1),
            (Records::Ready(Vec::new()), false, 0),
        ];
        for (records, is_loading, rows) in CASES {
            let mut room = Room::open(backend().with_records("agents", records.clone()));
            room.press("root:providers/open");
            let sections = room.page().sections;
            let list = sections
                .iter()
                .find(|section| section.id == "agents")
                .unwrap();
            assert_eq!(
                (list.loading, list.rows.len()),
                (is_loading, rows),
                "{records:?}"
            );
            assert!(list.detail.is_some() || rows == 1, "{records:?}");
        }
    }

    #[test]
    fn a_list_that_failed_is_asked_again() {
        let mut room = Room::open(backend().with_records("agents", Records::Failed));
        room.press("root:providers/open");
        room.press("agents:failed/retry");
        let want = ("agents".to_owned(), String::new(), RecordCommand::Refresh);
        assert_eq!(room.backend.commands(), [want]);
    }

    #[test]
    fn an_extension_in_trouble_says_so_at_the_top_of_its_page() {
        let trouble = Record::new("notes", "Notes crashed").status(settings::Tone::Error);
        let list = Record::new("notes", "Notes").opening(settings::PageId::of_extension("notes"));
        let backend = backend()
            .with_records("extension-trouble:notes", Records::Ready(vec![trouble]))
            .with_records("extensions", Records::Ready(vec![list]));
        let mut room = Room::open(backend);
        room.press("root:extensions/open");
        room.press("extensions:notes/open");
        let row = room.row("extension-trouble:notes:notes");
        assert_eq!(
            (row.title.as_str(), row.tone),
            ("Notes crashed", Tone::Error)
        );
    }
}
