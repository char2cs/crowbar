use crate::state::records::{Record, RecordAction};

impl Record {
    #[must_use]
    pub fn held(
        mut self,
        action: RecordAction,
    ) -> Self {
        self.held.push(action);
        self
    }

    #[must_use]
    pub fn held_actions(&self) -> &[RecordAction] {
        &self.held
    }

    #[must_use]
    pub fn renamable(mut self) -> Self {
        self.renamable = true;
        self
    }

    #[must_use]
    pub fn is_renamable(&self) -> bool {
        self.renamable
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_a_held_record_offers_stands_apart_from_its_buttons() {
        let bare = Record::new("lab", "Lab");
        assert!(bare.held_actions().is_empty() && !bare.is_renamable());
        let again = RecordAction::text("reconnect", "Connect again");
        let record = bare.held(again.clone()).renamable();
        assert_eq!(record.held_actions(), [again]);
        assert!(record.is_renamable() && record.offered_actions().is_empty());
    }
}
