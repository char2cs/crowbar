use crate::phone::panel::settings::opened::Opened;
use crate::phone::panel::settings::opened::trouble::Trouble;

impl Opened {
    pub(in crate::phone::panel::settings) fn takes_the_failure(
        &mut self,
        reason: &str,
    ) -> bool {
        let asker = self.asker.take();
        let Some(row) = asker.filter(|row| self.shows(row)) else {
            return false;
        };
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

#[cfg(test)]
mod tests {
    use store::Outcome;

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn the_row_that_asked_is_told_once_whatever_is_opened_meanwhile() {
        let failed = Outcome::Failed("No answer".into());
        let mut room = Room::open(backend());
        room.press("root:host/open");
        room.press("hosts:box/reconnect");
        room.press("hosts:box/rename");
        assert!(room.panel.hear_outcome(&failed));
        let told = room.row("hosts:box").detail;
        assert_eq!(told.as_deref(), Some("No answer"));
        assert!(!room.panel.hear_outcome(&failed), "one answer for one ask");
    }
}
