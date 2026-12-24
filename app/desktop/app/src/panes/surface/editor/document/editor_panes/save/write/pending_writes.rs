#[derive(Debug, Default)]
pub(crate) struct PendingWrites(std::collections::VecDeque<String>);

impl PendingWrites {
    pub(super) fn started(
        &mut self,
        text: &str,
    ) {
        self.0.push_back(text.to_owned());
    }

    pub(super) fn ended(&mut self) {
        self.0.pop_front();
    }

    pub(super) fn any(&self) -> bool {
        !self.0.is_empty()
    }

    pub(super) fn holds(
        &self,
        disk: &str,
    ) -> bool {
        self.0.iter().any(|written| written == disk)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn writes_stay_pending_until_as_many_end_and_a_stray_end_counts_nothing() {
        let mut writes = PendingWrites::default();
        writes.ended();
        writes.started("a");
        writes.started("b");
        writes.ended();
        assert!(writes.any() && writes.holds("b"), "one is left");
        assert!(!writes.holds("a"), "the first landed");
        writes.ended();
        assert!(!writes.any(), "none is");
    }
}
