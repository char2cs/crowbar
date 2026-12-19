#[derive(Debug, Default)]
pub(crate) struct PendingWrites(usize);

impl PendingWrites {
    pub(crate) const fn started(&mut self) {
        self.0 += 1;
    }

    pub(crate) const fn ended(&mut self) {
        self.0 = self.0.saturating_sub(1);
    }

    pub(crate) const fn any(&self) -> bool {
        self.0 > 0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn writes_stay_pending_until_as_many_end_and_a_stray_end_counts_nothing() {
        let mut writes = PendingWrites::default();
        writes.ended();
        writes.started();
        writes.started();
        writes.ended();
        assert!(writes.any(), "one is left");
        writes.ended();
        assert!(!writes.any(), "none is");
    }
}
