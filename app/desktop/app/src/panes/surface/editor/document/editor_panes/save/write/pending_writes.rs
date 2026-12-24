#[derive(Debug, Default)]
pub(crate) struct PendingWrites {
    sent: Option<String>,
    another: bool,
}

impl PendingWrites {
    pub(super) fn started(
        &mut self,
        text: &str,
    ) {
        self.sent = Some(text.to_owned());
    }

    pub(super) fn ask_another(&mut self) {
        self.another = true;
    }

    pub(super) fn ended(&mut self) -> bool {
        self.sent = None;
        std::mem::take(&mut self.another)
    }

    pub(super) fn any(&self) -> bool {
        self.sent.is_some()
    }

    pub(super) fn holds(
        &self,
        disk: &str,
    ) -> bool {
        self.sent.as_deref() == Some(disk)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_save_asked_while_one_is_on_its_way_is_told_once_when_that_one_ends() {
        let mut writes = PendingWrites::default();
        assert!(!writes.ended(), "a stray end");
        writes.started("a");
        writes.ask_another();
        assert!(writes.any() && writes.holds("a"));
        assert!(writes.ended());
        assert!(!writes.any(), "none is on its way");
        assert!(!writes.ended(), "once");
    }
}
