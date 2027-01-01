use settings::LookChoice;
use store::Asked;

use crate::phone::panel::settings::draw::mode::MODE;
use crate::phone::panel::settings::draw::page::row::id_of;
use crate::phone::panel::settings::opened::Opened;
use crate::phone::panel::settings::opened::record_name::RecordName;
use crate::phone::panel::settings::opened::trouble::Trouble;

impl Opened {
    pub(in crate::phone::panel::settings) fn takes_the_failure(
        &mut self,
        asked: &Asked,
        reason: &str,
    ) -> bool {
        let row = row_of(asked);
        if !self.shows(&row) {
            return false;
        }
        self.trouble = Some(Trouble {
            row,
            reason: reason.to_owned(),
        });
        true
    }

    fn shows(
        &self,
        id: &str,
    ) -> bool {
        let sections = self.shown.pages.iter().flat_map(|page| &page.sections);
        let mut rows = sections.flat_map(|section| &section.rows);
        rows.any(|row| row.id == id)
    }

    pub(in crate::phone::panel::settings) fn refuse(
        &mut self,
        reason: &str,
    ) {
        self.trouble = self.touched.clone().map(|row| Trouble {
            row,
            reason: reason.to_owned(),
        });
    }
}

fn row_of(asked: &Asked) -> String {
    match asked {
        Asked::Setting(key) if key.as_str() == LookChoice::MODE => MODE.to_owned(),
        Asked::Setting(key) => id_of(key),
        Asked::Record { source, record } => {
            let (source, record) = (source.clone(), record.clone());
            RecordName { source, record }.row()
        },
    }
}

#[cfg(test)]
mod tests {
    use settings::{Key, LookChoice};
    use store::{Asked, Outcome};

    use crate::phone::panel::settings::test_support::{Room, backend};

    fn failed(asked: Asked) -> Outcome {
        Outcome::Failed("No answer".into()).answering(asked)
    }

    #[test]
    fn the_row_of_the_command_is_told_whatever_is_pressed_meanwhile() {
        let mut room = Room::open(backend());
        room.press("root:host/open");
        room.press("hosts:box/reconnect");
        room.press("hosts:box/rename");
        assert!(
            room.panel
                .hear_outcome(&failed(Asked::record("hosts", "box")))
        );
        let told = room.row("hosts:box").detail;
        assert_eq!(told.as_deref(), Some("No answer"));
    }

    #[test]
    fn the_appearance_has_its_own_row() {
        let mut room = Room::open(backend());
        let asked = Asked::Setting(Key::new(LookChoice::MODE));
        assert!(room.panel.hear_outcome(&failed(asked)));
        let told = room.row("root:mode").detail;
        assert_eq!(told.as_deref(), Some("No answer"));
    }
}
