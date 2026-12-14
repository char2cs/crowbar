use crate::records::line::Line;
use crate::records::record::Record;
use crate::records::record_action::RecordAction;
use crate::records::record_flag::RecordFlag;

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
    pub fn update_waiting(
        mut self,
        line: Line,
    ) -> Self {
        self.update_waiting = Some(line);
        self
    }

    #[must_use]
    pub fn update_waiting_line(&self) -> Option<&Line> {
        self.update_waiting.as_ref()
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
        assert!(record.update_waiting_line().is_none());
        let waiting = record.update_waiting(Line::plain("0.9.1 waits for review"));
        assert_eq!(
            waiting.update_waiting_line().map(Line::text),
            Some("0.9.1 waits for review")
        );
    }
}
