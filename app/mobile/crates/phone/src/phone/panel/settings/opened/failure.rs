use store::Asked;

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
        Asked::Setting(key) => id_of(key),
        Asked::Record { source, record } => {
            let (source, record) = (source.clone(), record.clone());
            RecordName { source, record }.row()
        },
    }
}

#[cfg(test)]
mod tests {
    use store::{Asked, Outcome};

    use crate::phone::panel::settings::test_support::{Room, with_a_session};

    fn failed(asked: Asked) -> Outcome {
        Outcome::Failed("No answer".into()).answering(asked)
    }

    #[test]
    fn the_row_of_the_command_is_told_whatever_is_pressed_meanwhile() {
        let mut room = Room::open(with_a_session());
        room.press("root:active-sessions/open");
        room.press("sessions:chat/show");
        room.press("sessions:chat/kill");
        assert!(
            room.panel
                .hear_outcome(&failed(Asked::record("sessions", "chat")))
        );
        let told = room.row("sessions:chat").detail;
        assert_eq!(told.as_deref(), Some("No answer"));
    }
}
