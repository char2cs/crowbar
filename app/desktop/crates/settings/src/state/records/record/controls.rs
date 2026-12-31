mod held;

use crate::schema::PageId;
use crate::state::records::Record;
use crate::state::records::RecordAction;
use crate::state::records::RecordFlag;

impl Record {
    #[must_use]
    pub fn flag(
        mut self,
        flag: RecordFlag,
    ) -> Self {
        self.flags.push(flag);
        self
    }

    #[must_use]
    pub fn action(
        mut self,
        action: RecordAction,
    ) -> Self {
        self.actions.push(action);
        self
    }

    #[must_use]
    pub fn opening(
        mut self,
        page: PageId,
    ) -> Self {
        self.opens = Some(page);
        self
    }

    #[must_use]
    pub fn opens(&self) -> Option<&PageId> {
        self.opens.as_ref()
    }

    #[must_use]
    pub fn movable(mut self) -> Self {
        self.movable = true;
        self
    }

    #[must_use]
    pub fn flags(&self) -> &[RecordFlag] {
        &self.flags
    }

    #[must_use]
    pub fn offered_action(&self) -> Option<&RecordAction> {
        self.actions.first()
    }

    #[must_use]
    pub fn offered_actions(&self) -> &[RecordAction] {
        &self.actions
    }

    #[must_use]
    pub fn is_movable(&self) -> bool {
        self.movable
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn switches_keep_their_columns_and_dragging_is_opt_in() {
        let bare = Record::new("claude", "Claude Code");
        assert!(bare.offered_action().is_none() && !bare.is_movable());
        let record = bare
            .flag(RecordFlag::new("enabled", "Enable").on())
            .flag(RecordFlag::new("default", "Default"))
            .action(RecordAction::new("kill", "skull", "Kill"))
            .movable();
        let columns: Vec<(&str, bool)> = record
            .flags()
            .iter()
            .map(|flag| (flag.id(), flag.is_on()))
            .collect();
        assert_eq!(columns, [("enabled", true), ("default", false)]);
        assert!(record.offered_action().is_some() && record.is_movable());
        assert!(record.opens().is_none());
        let page = PageId::of_extension("dw");
        assert_eq!(record.opening(page.clone()).opens(), Some(&page));
    }
}
