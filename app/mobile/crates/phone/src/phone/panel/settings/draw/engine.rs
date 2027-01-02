use settings::{HOST_RECORDS, Line, Record, Records, Tone};
use sheet::{Choice, Control};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::opened::deed::Deed;

const CHOOSER: (&str, &str) = ("root:engine", "host");
const LABEL: &str = "Choose the computer these settings apply to";

pub(super) fn chooser(drawing: &mut Drawing<'_>) -> Option<Control> {
    let state = drawing.state;
    let chosen = state.engine_host()?;
    let hosts = state.engine_hosts();
    if hosts.len() < 2 {
        return None;
    }
    let choice = |host: &settings::EngineHost| Choice {
        id: host.id.clone(),
        title: host.name.clone(),
        detail: None,
        icon: None,
    };
    Some(Control::Select {
        id: drawing.offer(CHOOSER, Deed::EngineHost),
        label: LABEL.to_owned(),
        choices: hosts.iter().map(choice).collect(),
        chosen: Some(chosen.id.clone()),
    })
}

pub(super) fn away(drawing: &Drawing<'_>) -> Option<String> {
    let host = drawing.state.engine_host()?;
    let record = record_of(drawing, &host.id)?;
    match record.status_tone()? {
        Tone::Pending => Some(format!("Connecting to {}\u{2026}", host.name)),
        Tone::Error => Some(unreachable(&host.name, &record)),
        Tone::Neutral | Tone::Success | Tone::Warning => None,
    }
}

fn record_of(
    drawing: &Drawing<'_>,
    host: &str,
) -> Option<Record> {
    let Records::Ready(hosts) = drawing.source.records.records(HOST_RECORDS) else {
        return None;
    };
    hosts.into_iter().find(|record| record.id() == host)
}

fn unreachable(
    name: &str,
    record: &Record,
) -> String {
    let said = format!("{name} can\u{2019}t be reached right now.");
    let lines = record.lines().iter().map(Line::told);
    std::iter::once(said)
        .chain(lines)
        .collect::<Vec<_>>()
        .join(" ")
}

#[cfg(test)]
mod tests {
    use sheet::{Section, Value};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend, backend_of};

    type Case = (&'static [&'static str], [bool; 3]);
    type Told = (Option<String>, bool);

    const AWAY: &str = "Studio can\u{2019}t be reached right now. studio:3737 \u{b7} Offline";

    fn section(
        room: &Room,
        id: &str,
    ) -> Section {
        let mut sections = room.sheet().pages.remove(0).sections.into_iter();
        sections.find(|section| section.id == id).expect(id)
    }

    fn list_of(
        room: &mut Room,
        page: &str,
        list: &str,
    ) -> Told {
        room.press(&format!("root:{page}/open"));
        let mut sections = room.page().sections.into_iter();
        let list = sections.find(|section| section.id == list).expect(list);
        let page = page.to_owned();
        room.panel.hear(&sheet::Answer::LeavePage { page });
        (list.detail, list.loading)
    }

    #[test]
    fn only_the_engine_has_a_chooser_and_only_among_several_computers() {
        const CASES: [Case; 2] = [
            (&["studio"], [false, false, false]),
            (&["studio", "box"], [false, true, false]),
        ];
        for (hosts, want) in CASES {
            let room = Room::open(backend_of(hosts));
            let has = ["root:client", "root:engine", "root:extensions"]
                .map(|id| section(&room, id).chooser.is_some());
            assert_eq!(has, want, "{hosts:?}");
        }
    }

    #[test]
    fn the_chosen_computer_is_the_one_whose_settings_are_shown() {
        let mut room = Room::open(backend());
        let choice = "box".to_owned();
        room.set("root:engine/host", Value::Choice { choice });
        let Some(Control::Select { chosen, .. }) = section(&room, "root:engine").chooser else {
            panic!("a chooser");
        };
        assert_eq!(chosen.as_deref(), Some("box"));
        room.press("root:providers/open");
        let detail = room.page().detail.unwrap_or_default();
        assert!(detail.starts_with("Engine \u{b7} Build box"), "{detail}");
    }

    #[test]
    fn a_computer_that_is_away_is_said_to_be_and_nothing_loads_for_ever() {
        let away = Record::new("studio", "Studio")
            .status(Tone::Error)
            .line(Line::plain("studio:3737 \u{b7} Offline"));
        let far = Record::new("studio", "Studio").status(Tone::Pending);
        let connecting = "Connecting to Studio\u{2026}";
        for (record, told) in [(away, AWAY), (far, connecting)] {
            let backend = backend()
                .with_records("hosts", Records::Ready(vec![record]))
                .with_records("agents", Records::Loading)
                .with_records("extensions", Records::Ready(Vec::new()));
            let mut room = Room::open(backend);
            let details = ["root:client", "root:engine", "root:extensions"]
                .map(|id| section(&room, id).detail);
            let told = Some(told.to_owned());
            assert_eq!(details, [None, told.clone(), told.clone()]);
            assert_eq!(
                list_of(&mut room, "providers", "agents"),
                (told.clone(), false)
            );
            assert_eq!(
                list_of(&mut room, "extensions", "extensions"),
                (told, false)
            );
        }
    }
}
