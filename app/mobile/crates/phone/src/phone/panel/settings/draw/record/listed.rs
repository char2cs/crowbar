use settings::{Column, HOST_RECORDS, Record, RecordFlag};
use sheet::{Control, Row};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::draw::record::actions;
use crate::phone::panel::settings::draw::record::words::{icon, words};
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;
use crate::phone::panel::settings::opened::record_name::RecordName;
use crate::phone::panel::settings::settings_event::SettingsEvent;

const OPEN: &str = "open";
const CURRENT: &str = "Current";

fn name_of(
    source: &str,
    record: &Record,
) -> RecordName {
    RecordName {
        source: source.to_owned(),
        record: record.id().to_owned(),
    }
}

fn id_of(name: &RecordName) -> String {
    format!("{}:{}", name.source, name.record)
}

pub(in crate::phone::panel::settings::draw) fn switches(
    drawing: &mut Drawing<'_>,
    source: &str,
    record: &Record,
) -> Row {
    let name = name_of(source, record);
    let controls = flags(drawing, (&name, &[]), record);
    let row = worded(drawing, &name, record);
    drawing.told(Row { controls, ..row })
}

fn worded(
    drawing: &Drawing<'_>,
    name: &RecordName,
    record: &Record,
) -> Row {
    let (detail, tone) = words(record);
    Row {
        detail,
        tone,
        icon: icon(drawing, record),
        ..piece::row(&id_of(name), record.title())
    }
}

pub(in crate::phone::panel::settings::draw) fn listed(
    drawing: &mut Drawing<'_>,
    (source, columns): (&str, &[Column]),
    record: &Record,
) -> Row {
    let name = name_of(source, record);
    let row = worded(drawing, &name, record);
    if record.is_movable() {
        drawing.offer_to_carry(&row.id, Deed::Carry(name.clone()));
    }
    let opens = opens(drawing, (source, &row.id), record);
    let place = (&name, row.id.as_str());
    let actions = record.offered_actions();
    let has_room = opens.is_empty() && columns.is_empty();
    let shown = actions.iter().filter(|_| has_room).count();
    let (shown, held) = actions.split_at(shown);
    let menu = actions::menu(drawing, place, (record, held));
    let buttons = actions::buttons(drawing, place, shown);
    let controls = flags(drawing, (&name, columns), record).into_iter();
    drawing.told(Row {
        controls: controls.chain(opens).chain(buttons).collect(),
        menu,
        ..row
    })
}

fn opens(
    drawing: &mut Drawing<'_>,
    (source, row): (&str, &str),
    record: &Record,
) -> Vec<Control> {
    let page = record.opens().cloned();
    let page = page.map(|page| Deed::Go(Place::Page(page)));
    let host =
        (source == HOST_RECORDS).then(|| Deed::Leave(SettingsEvent::Host(record.id().to_owned())));
    let Some(deed) = page.or_else(|| host.clone()) else {
        return Vec::new();
    };
    let is_current = drawing.opening.host.as_deref() == Some(record.id());
    let mark = (host.is_some() && is_current).then(|| Control::Mark {
        label: CURRENT.to_owned(),
        on: true,
    });
    let id = drawing.offer((row, OPEN), deed);
    let open = Control::Open { id, text: None };
    mark.into_iter().chain([open]).collect()
}

fn flags(
    drawing: &mut Drawing<'_>,
    (name, columns): (&RecordName, &[Column]),
    record: &Record,
) -> Vec<Control> {
    let mut flag = |flag: &RecordFlag| switch(drawing, name, flag);
    if columns.is_empty() {
        return record.flags().iter().map(flag).collect();
    }
    let held = |column: &Column| {
        record
            .flags()
            .iter()
            .find(|flag| flag.id() == column.flag())
    };
    let blank = || Control::Readout {
        text: String::new(),
    };
    let cells = columns.iter().map(held);
    cells
        .map(|held| held.map_or_else(blank, &mut flag))
        .collect()
}

fn switch(
    drawing: &mut Drawing<'_>,
    name: &RecordName,
    flag: &RecordFlag,
) -> Control {
    let deed = Deed::Flag(name.clone(), flag.id().to_owned());
    Control::Switch {
        id: drawing.offer((&id_of(name), flag.id()), deed),
        label: flag.label().to_owned(),
        on: flag.is_on(),
        enabled: true,
    }
}

#[cfg(test)]
mod tests {
    use settings::{RecordCommand, Records};
    use sheet::{Answer, Icon, Value};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend, kind_of};

    const PNG: &str = "iVBORw0KGgo";

    fn agent(id: &str) -> Record {
        Record::new(id, id)
            .movable()
            .flag(RecordFlag::new("mcp", "Tools").on())
            .flag(RecordFlag::new("enabled", "Enabled"))
    }

    fn with_agents() -> Room {
        let bare = Record::new("third", "third")
            .movable()
            .flag(RecordFlag::new("enabled", "Enabled"));
        let agents = Records::Ready(vec![agent("first"), agent("second"), bare]);
        let mut room = Room::open(backend().with_records("agents", agents));
        room.press("root:providers/open");
        room
    }

    #[test]
    fn agents_are_carried_and_switched() {
        let carry = Answer::MoveRow {
            section: "agents".into(),
            row: "agents:second".into(),
            to: 0,
        };
        let switch = |id: &str, on| Answer::Set {
            id: id.into(),
            value: Value::Switch { on },
        };
        let flagged = |flag: &str, on| RecordCommand::SetFlag {
            flag: flag.into(),
            on,
        };
        let cases = [
            (carry, "second", RecordCommand::Move { to: 0 }),
            (
                switch("agents:first/mcp", false),
                "first",
                flagged("mcp", false),
            ),
            (
                switch("agents:first/enabled", true),
                "first",
                flagged("enabled", true),
            ),
        ];
        for (answer, record, command) in cases {
            let mut room = with_agents();
            assert_eq!(room.panel.hear(&answer), None);
            let want = ("agents".to_owned(), record.to_owned(), command);
            assert_eq!(room.backend.commands(), [want]);
        }
    }

    #[test]
    fn each_column_has_a_cell_in_every_row() {
        let room = with_agents();
        let sections = room.page().sections;
        let list = sections
            .iter()
            .find(|section| section.id == "agents")
            .unwrap();
        assert!(list.movable);
        assert_eq!(list.columns, ["Tools", "Enabled"]);
        let kinds = |row: &Row| row.controls.iter().map(kind_of).collect::<Vec<_>>();
        let kinds: Vec<_> = list.rows.iter().map(kinds).collect();
        let full = vec!["switch", "switch"];
        assert_eq!(kinds, [full.clone(), full, vec!["readout", "switch"]]);
    }

    #[test]
    fn an_agent_wears_its_own_picture_or_a_symbol() {
        let square = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><path d="M0 0h8v8h-8z"/></svg>"#;
        let robot = Record::new("first", "first").icon("robot");
        let cases = [
            (robot.clone().artwork(square), true),
            (robot.clone().artwork("no drawing"), false),
            (robot, false),
        ];
        for (agent, is_picture) in cases {
            let agents = Records::Ready(vec![agent]);
            let mut room = Room::open(backend().with_records("agents", agents));
            room.press("root:providers/open");
            let icon = room.row("agents:first").icon.unwrap();
            let is_drawn = matches!(&icon, Icon::Picture { data } if data.starts_with(PNG));
            assert_eq!(is_drawn, is_picture, "{icon:?}");
        }
    }

    #[test]
    fn a_host_is_marked_and_leads_to_itself() {
        for (id, kinds) in [("studio", vec!["mark", "open"]), ("box", vec!["open"])] {
            let mut room = Room::open(backend());
            room.press("root:host/open");
            let row = room.row(&format!("hosts:{id}"));
            assert_eq!(row.controls.iter().map(kind_of).collect::<Vec<_>>(), kinds);
            let event = room.press(&format!("hosts:{id}/open"));
            assert_eq!(event, Some(SettingsEvent::Host(id.into())));
            assert!(room.is_closed());
        }
    }
}
