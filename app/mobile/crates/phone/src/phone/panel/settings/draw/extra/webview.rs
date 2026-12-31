use settings::WebviewSection;
use sheet::{Control, Row, Section};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::settings_event::SettingsEvent;

const OPEN: &str = "open";

pub(in crate::phone::panel::settings::draw) fn section(
    drawing: &mut Drawing<'_>,
    view: &WebviewSection,
) -> Section {
    let id = format!("webview:{}", view.extension());
    let is_on = drawing.source.records.extension_is_on(view.extension());
    let page = SettingsEvent::ExtensionPage {
        extension: view.extension().to_owned(),
        name: view.name().to_owned(),
        entry: view.entry().to_owned(),
    };
    let open = is_on.then(|| Control::Open {
        id: drawing.offer((&id, OPEN), Deed::Leave(page)),
        text: None,
    });
    let row = Row {
        detail: (!is_on).then(|| format!("{} is off", view.name())),
        controls: open.into_iter().collect(),
        ..piece::row(&id, view.name())
    };
    piece::section(&id, vec![row])
}

#[cfg(test)]
mod tests {
    use settings::{PageId, Record, RecordFlag, Records};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn the_own_page_of_an_extension_opens_outside_the_sheet_while_it_is_on() {
        let page = SettingsEvent::ExtensionPage {
            extension: "notes".into(),
            name: "Notes".into(),
            entry: "settings.html".into(),
        };
        let flag = || RecordFlag::new("enabled", "On");
        for (flag, event) in [(flag().on(), Some(page)), (flag(), None)] {
            let notes = Record::new("notes", "Notes")
                .opening(PageId::of_extension("notes"))
                .flag(flag);
            let backend = backend().with_records("extensions", Records::Ready(vec![notes]));
            let mut room = Room::open(backend);
            room.press("root:extensions/open");
            room.press("extensions:notes/open");
            assert_eq!(room.press("webview:notes/open"), event);
            assert_eq!(room.is_closed(), event.is_some());
        }
    }
}
