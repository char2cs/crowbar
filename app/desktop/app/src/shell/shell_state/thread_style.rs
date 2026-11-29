pub(crate) trait ThreadStyle {
    fn drafts_new_threads(&self) -> bool;
}

impl ThreadStyle for store::Store {
    fn drafts_new_threads(&self) -> bool {
        store::Store::drafts_new_threads(self)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::FakeSpace;

    #[test]
    fn new_threads_are_drafted_until_the_terminal_is_preferred() {
        let space = FakeSpace::default();
        assert!(space.drafts_new_threads());
        space.prefer_terminal();
        assert!(!space.drafts_new_threads());
    }
}
