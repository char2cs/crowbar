use std::collections::BTreeMap;

use settings::State;
use sheet::{Entry, Group, Row, Tone};

use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::trouble::Trouble;
use crate::phone::panel::settings::opening::Opening;
use crate::phone::panel::settings::settings_source::SettingsSource;

pub(in crate::phone::panel::settings) struct Drawing<'a> {
    pub(in crate::phone::panel::settings) state: &'a State,
    pub(in crate::phone::panel::settings) source: &'a SettingsSource,
    pub(in crate::phone::panel::settings) opening: &'a Opening,
    pub(in crate::phone::panel::settings) trouble: Option<&'a Trouble>,
    pub(in crate::phone::panel::settings) offers: BTreeMap<String, (String, Deed)>,
}

impl Drawing<'_> {
    pub(in crate::phone::panel::settings) fn offer(
        &mut self,
        (row, part): (&str, &str),
        deed: Deed,
    ) -> String {
        let id = format!("{row}/{part}");
        self.offers.insert(id.clone(), (row.to_owned(), deed));
        id
    }

    pub(in crate::phone::panel::settings) fn offer_to_carry(
        &mut self,
        row: &str,
        deed: Deed,
    ) {
        self.offers.insert(row.to_owned(), (row.to_owned(), deed));
    }

    pub(in crate::phone::panel::settings) fn menu_of(
        &mut self,
        (row, part, title): (&str, &str, &str),
        deed: Deed,
    ) -> Group<Entry> {
        let entry = piece::entry((self.offer((row, part), deed), title));
        Group {
            title: None,
            entries: vec![entry],
        }
    }

    pub(in crate::phone::panel::settings) fn told(
        &self,
        row: Row,
    ) -> Row {
        let trouble = self.trouble.filter(|trouble| trouble.row == row.id);
        let Some(trouble) = trouble else {
            return row;
        };
        Row {
            detail: Some(trouble.reason.clone()),
            tone: Tone::Error,
            ..row
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::Records;

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn what_was_offered_before_is_gone_with_its_page() {
        let mut room = Room::open(backend().with_records("agents", Records::Failed));
        room.press("root:providers/open");
        let page = room.page().id;
        room.panel.hear(&sheet::Answer::LeavePage { page });
        room.press("agents:failed/retry");
        assert_eq!(room.backend.commands(), []);
    }
}
