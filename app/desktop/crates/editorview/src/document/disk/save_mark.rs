#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct SaveMark {
    pub(crate) saves: u64,
    pub(crate) autosave: bool,
}

impl SaveMark {
    #[must_use]
    pub const fn for_autosave(mut self) -> Self {
        self.autosave = true;
        self
    }

    #[must_use]
    pub const fn asks_autosave(self) -> bool {
        self.autosave
    }

    #[must_use]
    pub const fn same_save(
        self,
        other: Self,
    ) -> bool {
        self.saves == other.saves
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_mark_taken_for_an_autosave_still_names_the_same_save() {
        let mark = SaveMark::default();
        let asked = mark.for_autosave();
        assert!(asked.asks_autosave() && !mark.asks_autosave());
        assert!(asked.same_save(mark));
    }
}
